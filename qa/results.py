"""Offline installed acceptance for typed adjustment results."""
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

    for name in ['ledger','row','limits']:
        source(name, Path('examples/adjustments',name+'.eidra').read_text(encoding='utf8'))
    def link(stem):
        cli('link','ledger.eidra','--units','row,limits','--out',stem+'.eidra')
    link('joined')
    data=compare('joined')
    assert data['value']==105 and data['output'].splitlines()==[
        'row 3 empty','row 4 syntax','row 5 overflow','row 6 limit','row 7 shape','accepted 3']
    for f,e in [('joined.eidra','ref'),('joined.eib','vm')]:
        cli('test',f,'--engine',e)
    target='limits.within'
    cli('verify','joined.eidra','--function',target,'--out','within.receipt.json')
    assert cli('joined.eidra',target,'within.receipt.json',audit=True)['admissible']==201
    for unproved in ['row.adjustment','apply']:
        assert cli('verify','joined.eidra','--function',unproved,rc=3)['status']=='proof_unknown'
    source('limits',(root/'limits.eidra').read_text().replace('delta < 51','delta < 50'))
    link('broken')
    assert cli('verify','broken.eidra','--function',target,rc=1)['data']['counterexample']['call']=='limits.within(50)'
    for f,e in [('broken.eidra','ref'),('broken.eib','vm')]:
        if e=='vm':
            cli('compile','broken.eidra')
        assert cli('test',f,'--engine',e,rc=1)['diagnostic']['obligation']=='limits.within#range'
    def expr(name, value, ret='IntResult'):
        source(name,'edition 1; fn main() -> '+ret+' { return '+value+'; }')
    for i,(s,result) in enumerate([
        ('0',0),('-1',-1),('9223372036854775807',2**63-1),('-9223372036854775808',-2**63),
        ('','empty'),('01','syntax'),('-0','syntax'),('-','syntax'),(' 2','syntax'),
        ('+1','syntax'),('９','syntax'),('9223372036854775808','overflow'),
        ('-9223372036854775809','overflow'),('9'*4096,'overflow'),('9'*4096+'x','syntax')]):
        n='parse'+str(i)
        expr(n,'readInt("'+s+'")')
        info=compare(n)
        assert info['type']=='IntResult'
        assert info['value']==({'ok':result} if isinstance(result,int) else {'error':result})
    expr('lowfuel','readInt("'+'9'*4096+'")')
    compare('lowfuel','E2001',('--fuel','50'))
    expr('good','errInt("a'+'_'*30+'2")')
    assert compare('good')['value']=={'error':'a'+'_'*30+'2'}
    for i,s in enumerate(['','A','1code','bad-code','a'*33]):
        n='error'+str(i)
        expr(n,'errInt("'+s+'")')
        compare(n,'E2211')
    expr('eager','valueOr(okInt(3),1/0)','Int')
    compare('eager','E2201')
    expr('fallback','valueOr(errInt("absent"),-8)','Int')
    assert compare('fallback')['value']==-8
    for i,(val,code) in enumerate([
        ('readInt("1")','E1312'),('isOk(1)','E1301'),('valueOr(okInt(1))','E1308'),
        ('okInt(1)[0]','E1306'),('okInt(1)==okInt(1)','E1307'),('len(okInt(0))','E1309'),
        ('text(errInt("a"))','E1310'),('[okInt(1)]','E1305'),('push(okInt(1),1)','E1311')]):
        n='bad'+str(i)
        expr(n,val,'Int')
        assert cli('check',n+'.eidra',rc=1)['diagnostic']['code']==code
    expr('nested','[1]','List<IntResult>')
    assert cli('check','nested.eidra',rc=1)['diagnostic']['code']=='E1107'
    source('legacy','edition 1; fn readInt(IntResult: Int) -> Int { return IntResult; } fn main() -> Int { return readInt(7); }')
    assert compare('legacy')['value']==7
    source('effect','edition 1; task okInt() -> Int { return 1; } fn main() -> Int { return okInt(); }')
    assert cli('check','effect.eidra',rc=1)['diagnostic']['code']=='E1401'
    source('mut','edition 1; fn main() -> IntResult { var x: IntResult = okInt(42); set x = errInt("gone"); return x; }')
    assert compare('mut')['value']=={'error':'gone'}
    for file,expected in [('mut.eib','error(gone)'), ('parse0.eib','ok(0)')]:
        run=subprocess.run([bin_dir/('eidra.exe' if os.name=='nt' else 'eidra'),'run',file],
                           cwd=root,capture_output=True,timeout=15,check=True)
        assert run.stdout.decode().strip()==expected
    print('adjustments OK',data,hashlib.sha256((root/'joined.eib').read_bytes()).hexdigest())
