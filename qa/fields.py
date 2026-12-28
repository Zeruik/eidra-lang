"""Offline installed acceptance for intake and deterministic text fields."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")

bin_dir = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as folder:
    root = Path(folder)
    def cli(*args, rc=0, audit=False):
        tool = 'eidra-audit' if audit else 'eidra'
        exe = bin_dir / (tool + ('.exe' if os.name == 'nt' else ''))
        run = subprocess.run([exe, *args, *([] if audit else ['--json'])],
                             capture_output=True, cwd=root, timeout=15)
        assert run.returncode == rc, (args, run.stdout, run.stderr)
        return json.loads(run.stdout)

    def source(name, text):
        (root / (name+'.eidra')).write_bytes(text.encode())

    def compare(name, error=None, extra=()):
        src = name+'.eidra'
        cli('compile', src)
        reports = []
        for file, engine in [(src,'ref'),(name+'.eib','vm')]:
            r = cli('run', file, '--engine', engine, *extra, rc=int(error is not None))
            if error:
                assert r['diagnostic']['code'] == error, r
            else:
                assert r['data'].pop('engine') == engine
            reports.append(r)
        assert reports[0] == reports[1], reports
        return reports[0].get('data')

    for name in ['intake','delivery','policy']:
        source(name, Path('examples/intake',name+'.eidra').read_text(encoding='utf8'))
    cli('link','intake.eidra','--units','policy,delivery','--out','joined.eidra')
    data = compare('joined')
    assert data['value']==116 and data['output'].splitlines()==[
        'reject row '+str(i) for i in [2,3,4,6,7]]
    for image, engine in [('joined.eidra','ref'),('joined.eib','vm')]:
        cli('test',image,'--engine',engine)
    cli('verify','joined.eidra','--function','policy.accepted','--out','q.receipt.json')
    assert cli('joined.eidra','policy.accepted','q.receipt.json',audit=True)['admissible']==121
    assert cli('verify','joined.eidra','--function','delivery.quantity',rc=3)['status']=='proof_unknown'
    source('policy',(root/'policy.eidra').read_text().replace('qty > 0','qty > 1'))
    cli('link','intake.eidra','--units','delivery,policy','--out','bad.eidra')
    assert cli('verify','bad.eidra','--function','policy.accepted',rc=1)['data']['counterexample']['call']=='policy.accepted(1)'
    source('intake',(root/'intake.eidra').read_text().replace('"A|12"','"A|1"'))
    cli('link','intake.eidra','--units','policy,delivery','--out','badcall.eidra')
    compare('badcall','E2101')
    def expr(name, value, ret='Int'):
        source(name,'edition 1; fn main() -> '+ret+' { return '+value+'; }')
    for i,s in enumerate(['','-0','+2','-','02',' 1','1 ','1_0','0x1','１２','−1',
                          '9223372036854775808','-9223372036854775809','9'*2048,
                          '0','-1','9223372036854775807','-9223372036854775808']):
        n='num'+str(i)
        expr(n,'parseInt("'+s+'")','List<Int>')
        expect=[int(s)] if i>=14 else []
        assert compare(n)['value']==expect
    for i,(s,sep) in enumerate([('','|'),('::x::::','::'),('aaa','aa'),('🙂甲🙂','🙂')]):
        n='sep'+str(i)
        expr(n,'split("'+s+'","'+sep+'")','List<Text>')
        assert compare(n)['value']==s.split(sep)
    expr('limit','len(split("'+'|'*4095+'","|"))')
    assert compare('limit')['value']==4096
    expr('over','len(split("'+'|'*4096+'","|"))')
    compare('over','E2006')
    expr('blank','len(split("x",""))')
    compare('blank','E2210')
    expr('missing','parseInt("x")[0]')
    compare('missing','E2202')
    expr('fuel','len(split("'+'a'*4096+'","|"))')
    compare('fuel','E2001',('--fuel','50'))
    for n,val,code in [('arity','len(split("a"))','E1308'),('wrong','len(parseInt(1))','E1301')]:
        expr(n,val)
        assert cli('check',n+'.eidra',rc=1)['diagnostic']['code']==code
    source('legacy','edition 1; fn split(x: Int) -> Int { return x; } module old { fn parseInt() -> Int { return 7; } fn call() -> Int { return parseInt(); } } fn main() -> Int { return split(old.call()); }')
    assert compare('legacy')['value']==7
    source('effect','edition 1; task split() -> Int { return 1; } fn main() -> Int { return split(); }')
    assert cli('check','effect.eidra',rc=1)['diagnostic']['code']=='E1401'
    print('intake OK',data,hashlib.sha256((root/'joined.eib').read_bytes()).hexdigest())
