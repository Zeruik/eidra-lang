"""Offline installed acceptance for key-preserving folds."""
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

    fixtures={name:Path('examples/stocktake',name+'.eidra').read_text(encoding='utf8')
              for name in ['stock','entry','totals','limits']}
    for n,s in fixtures.items():
        source(n,s)
    def link(name,rc=0):
        return cli('link','stock.eidra','--units','totals,limits,entry','--out',name+'.eidra',rc=rc)
    link('joined')
    data=compare('joined')
    assert data['value']==[dict(sku=key,accepted=a,rejected=r,net=net,lastLine=line)
                          for key,a,r,net,line in [('A',3,1,5,6),('B',2,1,15,7),('',0,1,0,8),('C',1,0,27,9)]]
    for f,e in [('joined.eidra','ref'),('joined.eib','vm')]:
        cli('test',f,'--engine',e)
    target='limits.within'
    cli('verify','joined.eidra','--function',target,'--out','within.receipt.json')
    assert cli('joined.eidra',target,'within.receipt.json',audit=True)['admissible']==201
    assert cli('verify','joined.eidra','--function','grouped',rc=3)['status']=='proof_unknown'
    source('limits',fixtures['limits'].replace('delta < 51','delta < 50'))
    link('broken')
    assert cli('verify','broken.eidra','--function',target,rc=1)['data']['counterexample']['call']=='limits.within(50)'
    cli('compile','broken.eidra')
    for f,e in [('broken.eidra','ref'),('broken.eib','vm')]:
        assert cli('test',f,'--engine',e,rc=1)['diagnostic']['obligation']=='limits.within#range'
    source('limits',fixtures['limits'])
    for name,before,after,code in [
        ('key','.sku, rows','.change, rows','E1315'),('missing','.sku, rows','.tag, rows','E1314'),
        ('arg','totals.begin','totals.add','E1316'),('fn','totals.add','totals.other','E1207')]:
        assert before in fixtures['stock']
        source('stock',fixtures['stock'].replace(before,after))
        err=link(name,1)
        assert err['diagnostic']['code']==code and err['data']['unit']=='stock',err
    source('stock',fixtures['stock'])
    for name,before,after,code in [
        ('task','fn add','task add','E1401'),
        ('sig','item: Record(line: Int','item: Record(extra: Bool, line: Int','E1316')]:
        source('totals',fixtures['totals'].replace(before,after))
        assert link(name,1)['diagnostic']['code']==code
    for n,before,after,code in [
        ('seed','sku: key','sku: "wrong"','E2212'),
        ('step','sku: acc.sku','sku: "wrong"','E2212'),
        ('pre','item.line > acc.lastLine','item.line < acc.lastLine','E2101')]:
        source('totals',fixtures['totals'].replace(before,after))
        link(n)
        compare(n,code)
    source('totals',fixtures['totals'])
    # Indirect visibility is insufficient for reducer references.
    source('stock',fixtures['stock'].replace('import totals;',''))
    source('entry',fixtures['entry'].replace('import limits;', 'import limits; import totals;'))
    assert link('indirect',1)['diagnostic']['code']=='E1602'
    source('entry',fixtures['entry'])
    source('stock',fixtures['stock'])
    # A second workload: per-sensor transitions. Input order and the initial state
    # both affect the result. Python dictionaries preserve first appearance.
    template="""edition 1;
    fn start(k: Text) -> Record(sensor:Text, value:Int) {return record(sensor:k,value:1);}
    fn update(a:Record(value:Int,sensor:Text), r:Record(sensor:Text,n:Int)) -> Record(sensor:Text,value:Int) {
        return record(value:(a.value * 13 + r.n) % 100003, sensor:a.sensor);
    }
    fn main() -> List<Record(value:Int,sensor:Text)> {return foldBy(.sensor,[ROWS],start,update);}"""
    import random
    rng=random.Random(4701)
    keys=['z','é','é','', '测点', 'A', 'a', '🙂', 'x'*80]
    for case in range(4):
        observed={}
        rows=[]
        for i in range(120):
            k=rng.choice(keys)
            value=rng.randrange(200)
            observed[k]=(observed.get(k,1)*13+value)%100003
            rows.append('record(n:'+str(value)+',sensor:"'+k+'")')
        name='sensor'+str(case)
        source(name,template.replace('ROWS',','.join(rows)))
        assert compare(name)['value']==[dict(sensor=k,value=v) for k,v in observed.items()]
    tiny=template.replace('ROWS','record(sensor:"x",n:1)')
    source('wrongshape',tiny.replace('sensor:Text','other:Text',1).replace('sensor:k','other:k'))
    assert cli('check','wrongshape.eidra',rc=1)['diagnostic']['code']=='E1317'
    source('notrows',template.replace('ROWS','1'))
    assert cli('check','notrows.eidra',rc=1)['diagnostic']['code']=='E1315'
    source('legacy','edition 1; fn foldBy(n:Int) -> Int {return n;} fn main()->Int{return foldBy(7);}')
    assert compare('legacy')['value']==7
    print('stocktake OK', data, hashlib.sha256((root/'joined.eib').read_bytes()).hexdigest())
