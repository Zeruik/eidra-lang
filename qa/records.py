"""Offline installed acceptance for structural records."""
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

    for name in ['report','entry','batch','limits']:
        source(name,Path('examples/reconcile',name+'.eidra').read_text(encoding='utf8'))
    def link(n):
        cli('link','report.eidra','--units','batch,limits,entry','--out',n+'.eidra')
    link('joined')
    data=compare('joined')
    assert data['value']==[dict(sku='A',accepted=3,rejected=1,net=5),
                           dict(sku='B',accepted=2,rejected=1,net=15),
                           dict(sku='',accepted=0,rejected=1,net=0)]
    assert data['output'].splitlines()==['line 3 syntax','line 4 limit','line 8 shape']
    assert data['type']=='List<Record(accepted:Int,net:Int,rejected:Int,sku:Text)>'
    for f,e in [('joined.eidra','ref'),('joined.eib','vm')]:
        cli('test',f,'--engine',e)
    target='limits.within'
    cli('verify','joined.eidra','--function',target,'--out','within.receipt.json')
    assert cli('joined.eidra',target,'within.receipt.json',audit=True)['admissible']==201
    for unproved in ['entry.decode','batch.summarize']:
        assert cli('verify','joined.eidra','--function',unproved,rc=3)['status']=='proof_unknown'
    source('limits',(root/'limits.eidra').read_text().replace('delta < 51','delta < 50'))
    link('broken')
    assert cli('verify','broken.eidra','--function',target,rc=1)['data']['counterexample']['call']=='limits.within(50)'
    cli('compile','broken.eidra')
    for f,e in [('broken.eidra','ref'),('broken.eib','vm')]:
        assert cli('test',f,'--engine',e,rc=1)['diagnostic']['obligation']=='limits.within#range'
    def program(n,body):
        source(n,'edition 1; '+body)
    program('order','task emit(n: Int) -> Int { show text(n); return n; } task main() -> Record(a: Int, z: Int, aa: Int) { return record(z: emit(7), aa: emit(2), a: emit(1)); }')
    d=compare('order')
    assert d['output']=='7\n2\n1\n' and d['value']==dict(a=1,aa=2,z=7)
    assert d['type']=='Record(a:Int,aa:Int,z:Int)'
    program('trap','fn main() -> Record(z:Int,a:Int) { return record(z:1/0,a:[0][1]); }')
    compare('trap','E2201')
    program('alias','fn main() -> Record(sku: Text, valid: Bool, code: IntResult) { let r=record(code:errInt("limit"),sku:"货",valid:false); var a=[r]; let b=push(a,record(valid:true,code:okInt(0),sku:"B")); return a[0]; }')
    assert compare('alias')['value']==dict(sku='货',valid=False,code={'error':'limit'})
    program('legacy','fn record(Record: Int) -> Int { return Record; } fn main() -> Int { return record(17); }')
    assert compare('legacy')['value']==17
    program('exact','fn main() -> Int { return record(a:1,b:2,c:3,d:4,e:5,f:6,g:7,h:8).h; }')
    assert compare('exact')['value']==8
    program('loop','fn main() -> Int { var i=0; while i < 12000 { let x=record(a:1,b:2,c:3,d:4,e:5,f:6,g:7,h:8); set i=i+x.a; } return i; }')
    compare('loop','E2002')
    program('large','fn main() -> List<Record(a:Text)> { let x=record(a:"'+'a'*33000+'"); return [x,x]; }')
    compare('large','E2004')
    program('falsepost','fn main() -> Record(ok:Bool) ensures ready: result.ok; { return record(ok:false); }')
    compare('falsepost','E2101')
    for i,(expr,code) in enumerate([
        ('record(a:1,a:2).a','E1120'),('record(a:1,b:2,c:3,d:4,e:5,f:6,g:7,h:8,i:9).a','E1121'),
        ('record('+'x'*25+':1).a','E1121'),('record(a:[1]).a','E1313'),
        ('record(a:record(b:1)).a','E1313'),('record(sku:1).line','E1314'),('1.sku','E1314'),
        ('[record(a:1),record(b:1)][0].a','E1301'),('record(a:okInt(1)).a','E1312'),
        ('push(record(a:1),1)','E1311'),('record(a:1)==record(a:1)','E1307')]):
        n='bad'+str(i)
        program(n,'fn main() -> Int { return '+expr+'; }')
        err=cli('check',n+'.eidra',rc=1)['diagnostic']
        assert err['code']==code,(expr,err)
    program('effects','task go() -> Int { return 1; } fn main() -> Int { return record(x:go()).x; }')
    assert cli('check','effects.eidra',rc=1)['diagnostic']['code']=='E1401'
    for i,(typ,code) in enumerate([('Record()','E1121'),('Record(x:Int,x:Bool)','E1120'),
                                   ('Record(a:List<Int>)','E1313'),('Record(b:Int)','E1301')]):
        n='schema'+str(i)
        program(n,'fn main() -> '+typ+' { return record(a:1); }')
        assert cli('check',n+'.eidra',rc=1)['diagnostic']['code']==code
    print('reconcile OK',data,hashlib.sha256((root/'joined.eib').read_bytes()).hexdigest())
