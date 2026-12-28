"""Exercise real stdio servers without credentials, a model or an editor."""
import json
import pathlib
import subprocess
import sys


def call(executable, transport, requests, expected=0):
    raw = bytearray()
    for item in requests:
        message = json.dumps(dict(jsonrpc="2.0", **item), ensure_ascii=False).encode()
        if transport == "lsp":
            raw.extend(f"Content-Length: {len(message)}\r\n\r\n".encode() + message)
        else:
            raw.extend(message + b"\n")
    process = subprocess.run([str(executable), transport], input=bytes(raw),
                             capture_output=True, check=False, timeout=12)
    assert process.returncode == expected, (process.returncode, process.stderr)
    assert not process.stderr, process.stderr
    data = process.stdout
    if transport == "mcp":
        return [json.loads(x) for x in data.splitlines()]
    answers = []
    while data:
        header, data = data.split(b"\r\n\r\n", 1)
        length = int(header.split(b":")[1])
        answers.append(json.loads(data[:length]))
        data = data[length:]
    return answers


def request(method, params=None, ident=None):
    msg = {"method": method, "params": params or {}}
    if ident is not None:
        msg["id"] = ident
    return msg


def lsp(exe):
    uri = "untitled:eidra-synthetic"
    source = ('edition 1;\nfn twice(n: Int) -> Int {return n * 2;}\n'
              'fn main() -> Int {let note="𐐀汉字"; return twice(3);}')
    wrong = source.replace("twice(3)", 'twice("3")')
    doc = {"uri": uri}
    line = source.splitlines()[2]
    start = len(line[:line.index("twice")].encode("utf-16-le")) // 2
    point = {"line": 2, "character": start + 1}
    at = {"textDocument": doc, "position": point}
    messages = [
        request("initialize", {"capabilities": {}}, 1),
        request("initialized"),
        request("textDocument/didOpen", {"textDocument": dict(doc, version=1, text=wrong)}),
        request("textDocument/didChange", {"textDocument": dict(doc, version=2),
                "contentChanges": [{"text": source}]}),
        request("textDocument/hover", at, 2),
        request("textDocument/definition", at, 3),
        request("textDocument/rename", dict(at, newName="double"), 4),
        request("textDocument/completion", at, 5),
        request("textDocument/formatting", at, 6),
        request("textDocument/rename", dict(at, newName="main"), 7),
        request("textDocument/documentSymbol", at, 8),
        request("textDocument/prepareRename", at, 9),
        request("textDocument/didClose", {"textDocument": doc}),
        request("shutdown", ident=10), request("exit")
    ]
    replies = call(exe, "lsp", messages)
    direct = {item["id"]: item for item in replies if "id" in item}
    pushes = [item["params"]["diagnostics"] for item in replies if "method" in item]
    assert len(pushes) == 3
    assert pushes[0][0]["code"] == "E1301", pushes
    assert pushes[0][0]["range"]["start"]["character"] == start + 6
    assert pushes[1:] == [[], []]
    assert direct[1]["result"]["capabilities"]["positionEncoding"] == "utf-16"
    assert direct[2]["result"]["contents"]["value"] == "fn twice(n: Int) -> Int"
    assert direct[3]["result"]["range"]["start"] == {"line": 1, "character": 3}
    edits = direct[4]["result"]["changes"][uri]
    assert len(edits) == 2 and edits[1]["range"]["start"]["character"] == start
    assert any(x["label"] == "twice" for x in direct[5]["result"])
    assert "return twice(3);" in direct[6]["result"][0]["newText"]
    assert direct[7]["error"]["code"] == -32602
    assert len(direct[8]["result"]) == 2
    assert direct[9]["result"]["placeholder"] == "twice"
    assert direct[10]["result"] is None
    print("LSP OK | diagnostics -> fix, UTF-16, hover, definition, rename, completion, symbols, format")


choice = 'edition 1;fn main()->Int ensures same: result==7;{return match(okInt(7),.ok(x)->x,.err(x)->len(x));}'


def match_scope(exe):
    uri = "untitled:eidra-arms"
    doc = {"uri":uri}
    def point(index):
        return {"textDocument":doc,"position":{"line":0,"character":index}}
    messages = [
        request("initialize", {"capabilities":{}}, 1),
        request("initialized"),
        request("textDocument/didOpen", {"textDocument":dict(doc,version=1,text=choice)}),
        request("textDocument/rename", dict(point(choice.index("->x")+2),newName="amount"), 2),
        request("textDocument/hover", point(choice.index("len(x)")+4), 3),
        request("textDocument/completion", point(choice.index("match")), 4),
        request("shutdown", ident=5),request("exit")
    ]
    replies = {x["id"]:x for x in call(exe,"lsp",messages) if "id" in x}
    edits = replies[2]["result"]["changes"][uri]
    assert [e["range"]["start"]["character"] for e in edits]==[choice.index("ok(x)")+3,choice.index("->x")+2]
    assert replies[3]["result"]["contents"]["value"]=="x: Text"
    assert any(c["label"]=="match" for c in replies[4]["result"])
    print("LSP OK | distinct match scopes, completion, hover and local rename")


def mcp(exe):
    source = 'edition 1;fn f(x:Int in 0..5)->Int ensures inc:result>x;{return x+1;}'
    def tool(ident, name, **arguments):
        return request("tools/call", {"name": "eidra_" + name, "arguments": arguments}, ident)
    messages = [
        request("initialize", {"protocolVersion": "2025-06-18",
                "capabilities": {}, "clientInfo": {"name": "qa", "version": "1"}}, 1),
        request("notifications/initialized"),
        request("tools/list", ident=2),
        tool(3, "check", source=source),
        tool(4, "verify", source=source, function="f"),
        tool(5, "verify", source=source.replace("x+1", "x"), function="f"),
        tool(6, "format", source=source),
        tool(7, "check", path="../other"),
        tool(8, "run", source=source),
        tool(9, "check", source='edition 1; fn main() -> Int { return "错"; }'),
        tool(10, "check", source=choice),
        tool(11, "verify", source=choice, function="main"),
        tool(12, "check", source=choice.replace("len(x)", "x")),
    ]
    replies = {x["id"]: x for x in call(exe, "mcp", messages)}
    assert len(replies) == 12
    assert replies[10]["result"]["structuredContent"]["status"] == "checked"
    assert replies[11]["result"]["structuredContent"]["status"] == "proof_unknown"
    assert replies[12]["result"]["structuredContent"]["diagnostic"]["code"] == "E1321"
    assert len(replies[2]["result"]["tools"]) == 3
    assert replies[3]["result"]["structuredContent"]["status"] == "checked"
    assert replies[4]["result"]["structuredContent"]["status"] == "proved-in-subset"
    assert replies[5]["result"]["isError"]
    assert replies[5]["result"]["structuredContent"]["verification"]["counterexample"]["call"] == "f(0)"
    assert "return x + 1;" in replies[6]["result"]["structuredContent"]["source"]
    for i in (7, 8):
        assert replies[i]["error"]["code"] == -32602
    assert replies[9]["result"]["structuredContent"]["diagnostic"]["code"] == "E1301"
    print("MCP OK | initialize, list, check, verify, counterexample, format, refused paths and run")


if __name__ == "__main__":
    executable = pathlib.Path(sys.argv[1]).resolve(strict=True)
    lsp(executable)
    match_scope(executable)
    mcp(executable)
