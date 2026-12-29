"""Select an already unpacked portable installation in an owned, private folder."""
from pathlib import Path
import argparse, hashlib, os, subprocess, tempfile

OLD = "0.17.0-alpha.1"
NEW = "0.18.0-alpha.1"
SUFFIX = ".exe" if os.name == "nt" else ""

def select(root, version):
    if version not in (OLD,NEW):
        raise ValueError("Unexpected release")
    with tempfile.NamedTemporaryFile(dir=root,delete=False) as temp:
        temp.write(version.encode("ascii"))
        temp.flush()
        os.fsync(temp.fileno())
    try:
        os.replace(temp.name,root/"active")
    finally:
        Path(temp.name).unlink(missing_ok=True)

def switch(root, version, trusted_digest, probe):
    root=Path(root).resolve(strict=True)
    if version not in (OLD,NEW):
        raise ValueError("Unsupported release")
    active=root/"active"
    if active.is_symlink() or not active.is_file() or active.stat().st_size>40:
        raise ValueError("Missing or invalid selection")
    old=active.read_text(encoding="ascii").strip()
    if old not in (OLD,NEW) or old==version:
        raise ValueError("Unexpected current version")
    exe=root/version/"bin"/("eidra"+SUFFIX)
    if exe.resolve(strict=True)!=exe or exe.stat().st_size>32*1024*1024:
        raise ValueError("Invalid executable path")
    if hashlib.sha256(exe.read_bytes()).hexdigest()!=trusted_digest.lower():
        return "rejected"
    if not str(probe).endswith(".eib"):
        raise ValueError("Use a trusted EIB compatibility probe")
    # Check the target before activation. A failed post-switch probe restores
    # the previous selection. External users must serialize changes to this root.
    def invoke(*args):
        return subprocess.check_output([exe,*args],timeout=30,stderr=subprocess.DEVNULL)
    if invoke("version").strip()!=("eidra "+version).encode():
        return "rejected"
    ok=False
    select(root,version)
    try:
        if version==NEW:
            invoke("inspect",probe)
        invoke("run",probe,"--fuel","100000")
        ok=True
    except (OSError,subprocess.SubprocessError):
        return "rolled-back"
    finally:
        if not ok:
            select(root,old)
    return "active"

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("root",type=Path)
    p.add_argument("version",choices=(OLD,NEW))
    p.add_argument("trusted_digest",metavar="SHA256",help="Trusted target CLI SHA-256, after checking both archives")
    p.add_argument("probe",type=Path,help="Trusted relative EIB smoke test")
    status=switch(**vars(p.parse_args()))
    print(status)
    raise SystemExit({"active":0,"rejected":1,"rolled-back":2}[status])
