"""Run offline checks on staged native tools in an isolated prefix."""
from pathlib import Path
import tempfile, subprocess, shutil, hashlib, json, sys, time, statistics

source = Path(sys.argv[1]).resolve()
suffix = '.exe' if sys.platform == 'win32' else ''
names = ['eidra'+suffix, 'eidra-audit'+suffix]
def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

with tempfile.TemporaryDirectory(dir='.local', prefix='原生 测试 ') as td:
    base = Path(td).resolve()
    sentinel = base/'keep'
    sentinel.write_bytes(b'user')
    def stage(version):
        target = base/version
        target.mkdir()
        for name in names:
            shutil.copyfile(source/name, target/name)
            if not (target/name).stat().st_mode & 0o111: (target/name).chmod(0o755)
        return target
    def valid(target):
        return all(digest(target/n)==digest(source/n) for n in names)
    current = stage('alpha')
    assert valid(current)
    def run(*args, rc=0, audit=False):
        start=time.perf_counter()
        r=subprocess.run([current/names[int(audit)], *args], capture_output=True,timeout=12)
        assert r.returncode==rc,(args,r.stderr,r.stdout)
        return r.stdout.decode().strip(),(time.perf_counter()-start)*1000
    src='examples/signal.eidra'
    out=base.relative_to(Path.cwd())/'sample.eib'
    proof=base.relative_to(Path.cwd())/'sample.receipt.json'
    print(run('version')[0])
    run('check',src)
    run('compile',src,'--out',out)
    run('compile',src,'--out',out,rc=2)
    assert run('run',out)[0]==run('run',src,'--engine','ref')[0]=='samples = 5\n21'
    run('test',out)
    run('verify',src,'--out',proof)
    run(src,'normalize',proof,audit=True)
    run('verify','examples/fail/ceiling.eidra',rc=1)
    run('verify','examples/series.eidra',rc=3)
    run('run','examples/fail/loop.eidra','--fuel','30',rc=1)
    run('run','../outside.eidra',rc=2)
    previous=current
    current=stage('replacement')
    assert valid(current)
    run('run',out)
    (current/names[0]).write_bytes(b'corrupt')
    assert not valid(current)
    current=previous
    run('run',out)
    times=[round(run('run',out)[1],3) for _ in range(9)]
    print(json.dumps(dict(platform=sys.platform,artifact=digest(out),receipt=digest(proof),milliseconds=times,median=statistics.median(times))))
    for folder in [previous,base/'replacement']:
        for name in names:
            (folder/name).unlink()
        folder.rmdir()
    assert sentinel.read_bytes()==b'user'
    print('clean install, failure, same-version replacement, rollback, uninstall OK')
