"""Run after tools/reproduce.py in a clean checkout. Never substitute staged files."""
from pathlib import Path
import hashlib, json, subprocess, sys

if not __debug__:
    raise SystemExit("Assertions required")
root=Path(sys.argv[1])
evidence=json.loads((root/"reproduction.json").read_bytes())
assert evidence["commit"]==subprocess.check_output(["git","rev-parse","HEAD"]).decode().strip()
assert set(evidence["binaries"])=={s+"/"+t for s in ("linux","windows") for t in ("eidra","eidra-audit")}

def snapshot():
    return {p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in root.iterdir() if p.is_file()}

before=snapshot()
def reject(changed,reason):
    p=subprocess.run([sys.executable,"-I","-B","tools/package.py","--verified-inputs"],
                     input=json.dumps(changed).encode(),capture_output=True,timeout=30)
    assert p.returncode and reason.encode() in p.stderr,p.stderr[:300]
    assert snapshot()==before

reject(dict(evidence,commit="0"*40),"source changed")
for key in evidence["binaries"]:
    pins=evidence["binaries"].copy()
    pins[key]="0"*64
    reject(dict(evidence,binaries=pins),"stale build input: "+key)
print("Wrong source and all four wrong binary pins rejected, outputs unchanged")
