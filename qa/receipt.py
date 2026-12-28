"""Exercise the installed CLI, independent verifier and versioned LSP requests."""
import hashlib,json,os,subprocess as sp,sys,tempfile
from pathlib import Path
if not __debug__:raise SystemExit("Assertions required")
sys.path.insert(0,str(Path(__file__).resolve().parent))
from protocols import request,call
base=Path(sys.argv[1]).resolve()
exe=base/('eidra.exe' if os.name=='nt' else 'eidra')
audit=base/('eidra-audit.exe' if os.name=='nt' else 'eidra-audit')
bad=Path('examples/fail/seats.eidra').read_text(encoding='utf8')
good=bad.replace('return 1;', 'return 0;')
with tempfile.TemporaryDirectory(dir='.local') as folder:
    work=Path(folder)
    def run(*args,rc=0,tool=exe):
        p=sp.run([tool,*args],cwd=work,capture_output=True,timeout=20)
        assert p.returncode==rc,(args,p.stdout,p.stderr)
        return p.stdout.strip()
    name='sample.eidra'
    src=work/name
    for n in range(7):
        for broken,program in enumerate((good,bad)):
            src.write_bytes(program.replace('vacant(6)',f'vacant({n})').encode())
            img=f's{n}_{broken}.eib'
            run('compile',name,'--out',img)
            rc=int(n==6 and broken)
            for args in [(name,'--engine','ref'),(img,)]:
                r=json.loads(run('run',*args,'--json',rc=rc))
                if rc:assert r['diagnostic']['code']=='E2101'
                else:assert r['data']['value']==6-n
    src.write_bytes(good.encode())
    run('verify',name,'--out','a.receipt.json')
    def check(rc=0):
        return json.loads(run(name,'vacant','a.receipt.json',tool=audit,rc=rc))
    assert check()['admissible']==7
    src.write_bytes((good+'// annotation\n').encode())
    assert check(1)['diagnostic']['code']=='E4101'
    p=work/'a.receipt.json'
    raw=p.read_bytes()
    p.write_bytes(raw.replace(b'"6"',b'"5"'))
    assert check(1)['diagnostic']['code']=='E4100'
    p.write_bytes(raw)
    src.write_bytes(bad.encode())
    assert check(1)['status']=='rejected'
doc=dict(uri='untitled:demo',version=1)
at=dict(textDocument=doc,position=dict(line=12,character=12))
method='textDocument/eidraVerify'
messages=[request('initialize',{},1),request('initialized'),
    request('textDocument/didOpen',dict(textDocument=dict(doc,text=bad))),
    request(method,at,2),
    request('textDocument/didChange',dict(textDocument=dict(doc,version=2),contentChanges=[dict(text=good)])),
    request(method,at,3),
    request(method,dict(at,textDocument=dict(doc,version=2)),4),
    request('shutdown',{},5),request('exit')]
r={i['id']:i for i in call(exe,'lsp',messages) if 'id' in i}
assert r[2]['result']['verification']['counterexample']['call']=='vacant(6)'
assert r[3]['error']['code']==-32602
assert r[4]['result']['verification']['status']=='proved-in-subset'
assert r[4]['result']['sourceSha256']==hashlib.sha256(good.encode()).hexdigest()
print('PASS: 14 source/EIB pairs, audit mismatch controls, versioned LSP repair')

