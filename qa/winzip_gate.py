"""Audit public archives without launching either Eidra installation."""
import hashlib, io, json, os, pathlib, shutil, subprocess, sys, urllib.request, zipfile
from pathlib import Path

PINS = {
    "versions": {
        "0.21.0-alpha.1": {
            "tagCommit": "2389534a61c8f5a6ed4fece85f5f6f3daa17c96f",
            "releaseId": 501908481,
            "zip": [
                6634114,
                "402c48cae4f5725f3a89ed63adadb1e4e539bbc42323f3ebcb7e3ff0e2a734e2",
                963008502
            ],
            "sbom": "12908f7f4cbbbeef6c0884f8c6c193a2bc8876d790622a19a319176ee713e47a",
            "exe": {
                "eidra.exe": "483acb45079774236eecc6a166952c17f300ba2f01051caf8fe3dc209c73e74f",
                "eidra-audit.exe": "5a5a984c82c2cffebe866fe27846c4b3fc044c2c2895506f80d4e3586d92b6d3"
            }
        },
        "0.22.0-alpha.1": {
            "tagCommit": "b4eb62b051264610945bc5ccc458ceb8c6c1faeb",
            "releaseId": 501939087,
            "zip": [
                6735006,
                "1eb7f0cd016962e42c64a34eba6adc5c34648d86aa1305688dd5bea514975a8a",
                963164886
            ],
            "sbom": "3622f091b6aadb057f460e875dcff62367dc5c48c8ed3301359258330c7db853",
            "exe": {
                "eidra.exe": "9c5ade090116dce59190f7dbc5d1229d821cf6c2b7f271268b8818a0c9c1d8ca",
                "eidra-audit.exe": "51821ff60ff19ff2d617f71dadfc9f86b8cda5a7599c886aae89859a10fc3262"
            }
        }
    },
    "pr1": {
        "head": "810635722409ce9096693e2350e83040070aa88e",
        "guideBlob": "d9f1872e03cac2f3e4b1178868e4e03431eed298",
        "tutorialBlob": "6cdff995937c610b4c48ea341a8858233838d435",
        "helperBlob": "6fae5202f5b13af5135777e0b4417f1446962ad0",
        "helperSha256": "044136a837c2e9e26a3c286327b72fd506994fb1e2cc6689692d9906726d820c",
        "example": {
            "settle.eidrap": "2084c4cd5c82c334ff930feac649c3510ac89ffdeafb9831aef08b7c602d7359",
            "agreement.eidra": "f6066fa68341e383dd213d3ddfdb22aa86e73bf134342af41a038dbcd4f94dc9",
            "named.eidra": "947a353503941bf29a7677669934e02a8b4403598fbb28e5f0fd693bd97d827c",
            "ticket.eidra": "5fcc5d721ccbe9be3ec5e0045178c517450dc6f4e361e066c3d29433292586eb",
            "settle.eidra": "49f36f90ac21c4d8f89a9cff224f72cd45ce39ceeed940b5cd31680ecdaf4e6c",
            "slip.eidra": "7f3d4ce67d77d40ef7afa06fef09dc8c9871b44debebada18edaa356a8d803dc"
        }
    }
}
GO = "go1.27.5.windows-amd64.zip"
SHA = "d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847"
REPO = "Zeruik/eidra-lang"
BASE = "https://github.com/" + REPO
ROOT = Path("安装 根")
WORK = Path("探针 工作区")

def need(ok, why):
    if not ok:
        raise SystemExit("HOLD " + str(why))

def sha(data):
    return hashlib.sha256(data).hexdigest()

def get(url, limit, digest=None):
    req = urllib.request.Request(url, headers={"User-Agent":"eidra-public-review"})
    with urllib.request.urlopen(req, timeout=60) as r:
        need(r.url.startswith("https://") and r.status == 200, "transport")
        data = r.read(limit+1)
    need(len(data) <= limit and (digest is None or sha(data) == digest), url)
    return data

def unpack(data, limit, dirs=False):
    result, seen = {}, set()
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        need(sum(i.file_size for i in z.infolist()) <= limit, "expanded size")
        for i in z.infolist():
            k = i.filename
            parts = k.removesuffix("/").split("/")
            need(k == i.orig_filename and k.casefold() not in seen and
                 all(p and p == p.rstrip(" .") and not pathlib.PureWindowsPath(p).is_reserved()
                     and not any(c in '\\:<>"|?*' or ord(c)<32 for c in p) for p in parts)
                 and (i.external_attr >> 16) & 0o170000 in (0,0o100000,0o040000)
                 and not (i.external_attr & 0x400), "archive entry")
            seen.add(k.casefold())
            if i.is_dir():
                need(dirs, "unexpected directory")
            else:
                result[k] = z.read(i)
    return result

def write(folder, files):
    folder.mkdir()
    for k,v in files.items():
        p = folder/k
        p.parent.mkdir(parents=True, exist_ok=True)
        with p.open("xb") as f:
            f.write(v)

def manifest(files):
    return "".join(f"{sha(v)}  {k}\n" for k,v in sorted(files.items())).encode()

def git(*args):
    out = subprocess.check_output(["git","-C","origin",*args],timeout=90)
    return out if args[0]=="archive" else out.strip()

def build(version, info, go):
    rev = info["tagCommit"]
    tag = "v"+version
    meta = json.loads(get("https://api.github.com/repos/"+REPO+"/releases/tags/"+tag, 500000))
    name = "eidra-"+version+"-windows-amd64.zip"
    size, digest, aid = info["zip"]
    need(meta["id"] == info["releaseId"] and meta["tag_name"] == tag and meta["prerelease"]
         and not meta["draft"] and meta["author"]["login"] == "github-actions[bot]"
         and [(a["id"],a["size"],a["digest"]) for a in meta["assets"] if a["name"]==name]
         == [(aid,size,"sha256:"+digest)], "release metadata")
    git("fetch","--no-tags","--depth=1",BASE+".git","refs/tags/"+tag)
    need(git("rev-parse","FETCH_HEAD^{commit}").decode() == rev, tag)
    git("fsck","--strict","--no-reflogs",rev)
    files = unpack(git("archive","--format=zip",rev), 48<<20, True)
    lock = json.loads(files["toolchains.lock.json"])
    need(lock["modules"] == [] and lock["go"]["windows-amd64"] ==
         {"url":"https://dl.google.com/go/"+GO,"sha256":SHA}, "lock")
    src = Path("src-"+version)
    write(src, files)
    dest = src/".local"/"bin"
    dest.mkdir(parents=True)
    subprocess.run([go,"build","-o",str(dest.resolve())+os.sep,"./cmd/..."],cwd=src,check=True,timeout=300)
    files["SOURCE_COMMIT"] = (rev+"\n").encode()
    for exe, expected in info["exe"].items():
        binary = (dest/exe).read_bytes()
        print(version,exe,"rebuilt",sha(binary),flush=True)
        need(sha(binary)==expected, exe)
        files["bin/"+exe] = binary
    url = BASE+"/releases/download/"+tag+"/"+name
    sbom = json.loads(get(url+".cdx.json",1000000,info["sbom"]))
    for item in sbom["components"][1:]:
        need(item["properties"].pop()=={"name":"eidra:archive-sha256","value":digest}
             and item["properties"]==[{"name":"eidra:source-commit","value":rev}]
             and item["hashes"][0]["content"]==info["exe"][item["name"]], "SBOM")
    files["sbom.cdx.json"] = json.dumps(sbom,indent=2).encode()
    files["MANIFEST.sha256"] = manifest(files)
    data = get(url,size,digest)
    need(len(data)==size, "size")
    archive = unpack(data,64<<20)
    need(archive.keys()==files.keys(), "file set")
    for k,v in files.items():
        need(archive[k]==v, k)
    print(tag,rev,digest,len(files),sha(files["MANIFEST.sha256"]))
    write(ROOT/version,archive)

def snapshot():
    for version in PINS["versions"]:
        d = ROOT/version
        files = {}
        for p in d.rglob("*"):
            need(not p.is_symlink() and not p.is_junction(), "link")
            if p.is_file():
                files[p.relative_to(d).as_posix()] = p.read_bytes()
        m = files.pop("MANIFEST.sha256")
        need(manifest(files)==m, "installed manifest")
        print(version, len(files),sha(m))
        yield version,sha(m)

need(sys.version_info[:2]==(3,12) and os.name=="nt" and os.getenv("HOST_KIND")=="github-hosted"
     and os.getenv("GITHUB_REPOSITORY")==REPO and os.getenv("GITHUB_REF")=="refs/heads/check-winzip-81063572", "host")
if sys.argv[1:] == ["after"]:
    before = json.loads(Path("before.json").read_bytes())
    for ROOT in (ROOT,Path("对照 安装")):
        need(dict(snapshot()) == before,"changed files")
    sys.exit(0)
need(len(sys.argv)==1 and shutil.disk_usage(".").free > 5<<30, "resources")
catalog = json.loads(get("https://go.dev/dl/?mode=json&include=all", 20000000))
need([f["sha256"] for v in catalog for f in v["files"] if f["filename"]==GO]==[SHA], "Go catalog")
write(Path("sdk"),unpack(get("https://dl.google.com/go/"+GO,160<<20,SHA),650<<20,True))
go = Path("sdk/go/bin/go.exe").resolve()
os.environ.update(GOROOT=str(go.parents[1]),GOCACHE=str(Path("cache").resolve()),
    GOENV="off",GOTOOLCHAIN="local",GOWORK="off",GOPROXY="off",CGO_ENABLED="0",
    GOMAXPROCS="1",GOFLAGS="-buildvcs=false -trimpath -mod=readonly -p=1",
    GOAMD64="v1",GOMEMLIMIT="160MiB",GOOS="windows",GOARCH="amd64",GIT_TERMINAL_PROMPT="0")
need(subprocess.check_output([go,"version"]).strip()==b"go version go1.27.5 windows/amd64","Go")
subprocess.run(["git","init","--bare","origin"],check=True)
ROOT.mkdir()
for ver,record in PINS["versions"].items():
    build(ver,record,go)
pr = PINS["pr1"]
need(sha((ROOT/"0.22.0-alpha.1/tools/switch_version.py").read_bytes())==pr["helperSha256"],"helper")
write(WORK,{k:get("https://raw.githubusercontent.com/"+REPO+"/"+pr["head"]+
                  "/examples/ticketinput/"+k,64000,v) for k,v in pr["example"].items()})
Path("before.json").write_text(json.dumps(dict(snapshot())),encoding="ascii")
