"""Measure the installed language server while opening project examples and editing one."""
from pathlib import Path
import json, subprocess, sys
from migration import WIN, EXT, peak

def frame(method, params, ident=None):
    obj = dict(jsonrpc="2.0", method=method, params=params)
    if ident is not None:
        obj["id"] = ident
    data = json.dumps(obj, ensure_ascii=False).encode()
    return b"Content-Length: %d\r\n\r\n" % len(data) + data

def workload():
    messages = [frame("initialize", {"capabilities":{}}, 1), frame("initialized",{})]
    paths = sorted(Path("examples").rglob("*.eidra"))
    for name in paths:
        doc = dict(uri="untitled:"+name.as_posix(), text=name.read_text(encoding="utf8"), version=1)
        messages.append(frame("textDocument/didOpen",dict(textDocument=doc)))
    name = Path("examples/fail/type.eidra")
    fixed = name.read_text(encoding="utf8").replace('"42"', '42')
    messages.append(frame("textDocument/didChange",dict(
        textDocument=dict(uri="untitled:"+name.as_posix(), version=2),contentChanges=[dict(text=fixed)])))
    messages.extend([frame("shutdown",{},2),frame("exit",{})])
    return b"".join(messages),len(paths)

def session(command, payload, count):
    if not WIN:
        command = ["/usr/bin/time","-f","%M",*command]
    with subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as p:
        data,err = p.communicate(payload,timeout=60)
        assert p.returncode==0,err
        measured = peak(p) if WIN else 1024*int(err.strip())
    pushes = []
    while data:
        h,body=data.split(b"\r\n\r\n",1)
        size=int(h.split(b":")[1])
        reply=json.loads(body[:size])
        data=body[size:]
        assert "error" not in reply
        if "method" in reply: pushes.append(reply["params"]["diagnostics"])
    assert len(pushes)==count+1 and pushes[-1]==[]
    assert [d["code"] for group in pushes for d in group]==["E1301"]
    assert measured>0
    return measured

if __name__=="__main__":
    if not __debug__: raise RuntimeError("Assertions required")
    raw,n=workload()
    executable=Path(sys.argv[1]).resolve()/("eidra"+EXT)
    results=[session([executable,"lsp"],raw,n) for _ in range(3)]
    print(json.dumps(dict(platform=sys.platform,documents=n,peakBytes=results)))
