"""Build portable archives from tracked sources and staged native tools."""
from pathlib import Path
import subprocess, zipfile, tarfile, gzip, hashlib, io, json

def digest(data):
    return hashlib.sha256(data).hexdigest()

version="0.16.0-alpha.1"
root = Path(".local")/("release-"+version)
root.mkdir(parents=True,exist_ok=True)
if not __debug__: raise SystemExit("Package validation requires assertions")
if subprocess.check_output(["git","status","--porcelain"]).strip():
    raise RuntimeError("Commit reviewed files before packaging")
commit=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
archive=subprocess.check_output(["git","archive","--format=zip",commit])
with zipfile.ZipFile(io.BytesIO(archive)) as z:
    files={i.filename:z.read(i) for i in z.infolist() if not i.is_dir()}
for key in files:
    if ".." in Path(key).parts or key in {"PROJECT-MISSION.md","AGENTS.md"} or key.startswith(".local/"):
        raise ValueError(key)
if version.encode() not in files["internal/core/model.go"]:
    raise ValueError("version mismatch")
files["SOURCE_COMMIT"]=(commit+"\n").encode()
outputs = []
for platform, folder, ext in [("windows-amd64","bin",".exe"),("linux-amd64","linux","")]:
    paths = dict(files)
    parts = [{"type":"library","name":"Go runtime and standard library","version":"1.27.5","licenses":[{"license":{"id":"BSD-3-Clause"}}]}]
    for stem in ("eidra","eidra-audit"):
        name = stem+ext
        data = (Path(".local")/folder/name).read_bytes()
        assert version.encode() in data
        assert data.startswith(b"MZ" if ext else b"\x7fELF")
        private = {str(p).lower().replace("\\", "/").encode() + b"/"
                   for p in (Path.cwd().resolve(), Path.home().resolve()) if p.parent != p}
        normalized = data.lower().replace(b"\\", b"/")
        assert not any(prefix in normalized for prefix in private | {b":/users/", b"/home/"})
        paths["bin/"+name] = data
        parts.append({"type":"application","name":name,"version":"0.16.0-alpha.1","hashes":[{"alg":"SHA-256","content":digest(data)}]})
    paths["sbom.cdx.json"] = json.dumps({"bomFormat":"CycloneDX","specVersion":"1.5","version":1,"components":parts},indent=2).encode()
    paths["MANIFEST.sha256"] = "".join(f"{digest(v)}  {k}\n" for k,v in sorted(paths.items())).encode()
    path = root/("eidra-0.16.0-alpha.1-"+platform+(".zip" if ext else ".tar.gz"))
    if ext:
        with zipfile.ZipFile(path,"w") as z:
            for k,v in sorted(paths.items()):
                z.writestr(zipfile.ZipInfo(k),v,compress_type=zipfile.ZIP_DEFLATED)
        with zipfile.ZipFile(path) as z:
            assert all(z.read(k)==v for k,v in paths.items())
    else:
        with path.open("wb") as dst, gzip.GzipFile(filename="",mode="wb",fileobj=dst,mtime=0) as gz, tarfile.open(mode="w",fileobj=gz) as t:
            for k,v in sorted(paths.items()):
                info=tarfile.TarInfo(k)
                info.mode=0o755 if k.startswith("bin/") else 0o644
                info.size=len(v)
                t.addfile(info,io.BytesIO(v))
        with tarfile.open(path) as t:
            assert all(t.extractfile(k).read()==v for k,v in paths.items())
    outputs.append(digest(path.read_bytes())+"  "+path.name)
(root/"SHA256SUMS").write_bytes(("\n".join(outputs)+"\n").encode())
print(*outputs,sep="\n")
