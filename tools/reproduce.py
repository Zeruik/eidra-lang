"""Rebuild the candidate from archived Git sources and compare both distributions."""
from pathlib import Path
import hashlib, io, json, os, subprocess, sys, tempfile, zipfile, zlib

if not __debug__:
    raise SystemExit("Checks require assertions")
root=Path.cwd()
if not (root/"tools/reproduce.py").is_file():
    raise SystemExit("Start in the checkout root")
if subprocess.check_output(["git","status","--porcelain"]):
    raise SystemExit("Commit reviewed changes first")
env=dict(os.environ,GOENV="off",GOTOOLCHAIN="local",GOWORK="off",GOPROXY="off",
         CGO_ENABLED="0",GOMAXPROCS="1",GOFLAGS="-buildvcs=false -trimpath -mod=readonly -p=1",
         GOAMD64="v1",GOMEMLIMIT="160MiB")
version="0.22.0-alpha.1"
commit=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
go=subprocess.check_output(["go","version"],env=env,text=True).strip()
assert " go1.27.5 " in go
evidence=dict(commit=commit,toolchain=go,python=sys.version.split()[0],zlib=zlib.ZLIB_RUNTIME_VERSION,
              flags=env["GOFLAGS"],version=version,binaries={})
def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()
local=root/".local"
local.mkdir(exist_ok=True)
archive=subprocess.check_output(["git","archive","--format=zip",commit])
with tempfile.TemporaryDirectory(dir=local) as folder:
    with zipfile.ZipFile(io.BytesIO(archive)) as z:
        z.extractall(folder)
    for system,name,suffix in [("windows","bin",".exe"),("linux","linux","")]:
        env.update(GOOS=system,GOARCH="amd64")
        for base in [root,Path(folder)]:
            dest=base/".local"/name
            dest.mkdir(parents=True,exist_ok=True)
            subprocess.run(["go","build","-o",str(dest)+os.sep,"./cmd/..."],cwd=base,env=env,check=True)
        for stem in ["eidra","eidra-audit"]:
            rel=Path(".local")/name/(stem+suffix)
            one=digest(root/rel)
            assert one==digest(Path(folder)/rel),rel
            evidence["binaries"][system+"/"+stem]=one
out=local/("release-"+version)
def package():
    subprocess.run([sys.executable,"-I","-B","tools/package.py","--verified-inputs"],
                   input=json.dumps(evidence).encode(),check=True)
    sums=(out/"SHA256SUMS").read_text()
    for line in sums.splitlines():
        expected,path=line.split("  ")
        assert digest(out/path)==expected
    return sums
first=package()
second=package()
assert first==second,"non-reproducible archives"
evidence["archives"]=[line for line in first.splitlines() if not line.endswith(".cdx.json")]
evidence["supplements"]=[line for line in first.splitlines() if line.endswith(".cdx.json")]
(out/"reproduction.json").write_bytes((json.dumps(evidence,indent=2)+"\n").encode())
print("Matching binaries from two source roots and identical archive hashes")
