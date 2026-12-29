"""Compare 0.21 and the development checker in disposable synthetic projects."""
from pathlib import Path
import itertools,json,os,subprocess,sys,tempfile
if not __debug__: raise SystemExit('assertions required')
old,new=[Path(d).resolve() for d in sys.argv[1:]]
ext='.exe' if os.name=='nt' else ''
m='packing.eidrap'
with tempfile.TemporaryDirectory(dir='.local',prefix='装箱 ') as tmp:
    root=Path(tmp)
    def cli(*args,rc=0,tool=new,audit=False):
        exe=tool/(('eidra-audit' if audit else 'eidra')+ext)
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=30)
        assert p.returncode==rc,(args,rc,p.returncode,p.stdout[:550],p.stderr[:120])
        return json.loads(p.stdout)
    def write(f,s):
        (root/f).write_bytes(s.encode())
    def copy(name):
        for p in Path('examples',name).glob('*.eidra*'):
            (root/p.name).write_bytes(p.read_bytes())
    def build(manifest=m,tool=new):
        return cli('build',manifest,tool=tool)['data']['entries']
    copy('stock')
    baseline=build('stock.eidrap',old)
    for a,b in zip(baseline,build('stock.eidrap'),strict=True):
        assert (root/a['image']).read_bytes()==(root/b['image']).read_bytes()
        assert cli('run',a['image'])['data']==cli('run',a['image'],tool=old)['data']
    # Replay the old counterexample with and without a caller-owned law.
    reads=(root/'readings.eidra').read_text()
    wrong=reads.replace('len(values) - 1','0')
    write('readings.eidra',wrong)
    swapped=build('stock.eidrap')
    assert [cli('run',r['image'])['data']['value'] for r in swapped]==[20,20]
    assert [r['report']['roleInstances'] for r in swapped]==[r['report']['roleInstances'] for r in baseline]
    law='ensures latest: match(base, .ok(x) -> result == correction, .err(e) -> result == base);'
    def protect(text):
        return text.replace('-> Result<T> {\n        try first', '-> Result<T> '+law+' {\n        try first')
    write('readings.eidra',protect(reads))
    assert [cli('run',r['image'])['data']['value'] for r in build('stock.eidrap')]==[9,16]
    write('readings.eidra',protect(wrong))
    for row in build('stock.eidrap'):
        for args in [(row['image'],),(row['entry']+'.eidra','--project','stock.eidrap','--engine','ref')]:
            assert cli('run',*args,rc=1)['diagnostic']['obligation']=='readings.current#latest'
    print('stock 9/16 -> 20/20, protected mutation stopped at readings.current#latest')
    write('readings.eidra',reads)
    write('signal.eidra',Path('examples/signal.eidra').read_text(encoding='utf8'))
    for tool,label in [(old,'old'),(new,'new')]:
        cli('verify','signal.eidra','--out',label+'.receipt.json',tool=tool)
        assert json.loads((root/(label+'.receipt.json')).read_bytes())['schema']=='eidra.receipt/1'
        cli('signal.eidra','normalize','old.receipt.json',audit=True,tool=tool)
    assert (root/'old.receipt.json').read_bytes()==(root/'new.receipt.json').read_bytes()
    write('signal.eidra',(root/'signal.eidra').read_text()+'\n')
    assert cli('signal.eidra','normalize','old.receipt.json',audit=True,rc=1)['diagnostic']['code']=='E4101'
    copy('packing')
    rev=(root/'revision.eidra').read_text()
    desk=(root/'desk.eidra').read_text()
    def pair():
        row=build()[0]
        vm=cli('run',row['image'])['data']
        ref=cli('run','desk.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return row,vm
    base,res=pair()
    assert res['value']==['3','-2','slots','trays_1']
    assert cli('project',m,tool=old,rc=1)['diagnostic']['code']=='E1307'
    assert cli('run',base['image'],tool=old,rc=1)['diagnostic']['code']=='E3200'
    cli('link','desk.eidra','--project',m,'--out','joined.eidra')
    for name in ['revision.replace','revision.finalSlot','plan.surplus']:
        assert cli('verify','joined.eidra','--function',name,rc=3)['status']=='proof_unknown'
    for eng in ['ref','vm']:cli('test',m,'--engine',eng)
    def oracle(a,b,c):
        for label,items in [('trays',a),('trays',b),('labels',c)]:
            for i,x in enumerate(items,1):
                if not 0<=x<=500:return label+'_'+str(i)
        if len(b)!=len(c):return 'slots'
        return str(c[-1]-b[-1])
    cases=list(itertools.product([[3,8],[8,3],[1,-1]],[[8,3],[8,8],[500],[501],[0,-1]],[[9,6],[5],[1,501],[-1]]))
    calls=','.join('ticket('+','.join(json.dumps(a) for a in case)+')' for case in cases)
    write('desk.eidra',desk.split('fn main')[0]+'fn main()->List<Text>{return ['+calls+'];}')
    grid=pair()[1]
    assert grid['value']==[oracle(*args) for args in cases]
    write('desk.eidra',desk)
    def replace(trial):
        write('trial.eidra',trial)
        plan=cli('project',m,'--replace','revision=trial')['data']
        assert plan['accepted'] and not plan['changes'] and plan['behavior']=='unknown'
        entry=plan['entries'][0]
        assert entry['beforeRoleInstances']==entry['afterRoleInstances'] and entry['evidence']=='stale'
        assert (root/'revision.eidra').read_text()==rev
        return plan['contractEdits']
    stale=rev.replace('return fresh;', 'return old;')
    early=rev.replace('succeed rows[len(rows) - 1]', 'succeed rows[0]')
    failure=rev.replace('try old = base;', 'if !isOk(base) { fail "wrong"; } try old = base;')
    for trial,law in [(stale,'replace#exact'),(early,'finalSlot#last'),(failure,'replace#exact')]:
        assert replace(trial)==[]
        write('revision.eidra',trial)
        errors=[]
        for eng in ['ref','vm']:
            r=cli('run','desk.eidra','--project',m,'--engine',eng,rc=1)
            d=r['diagnostic']
            assert d['code']=='E2101' and d['obligation']=='revision.'+law and r['data']['unit']=='revision',r
            errors.append(d)
        assert errors[0]==errors[1]
        assert cli('run',build()[0]['image'],rc=1)['diagnostic']['obligation']=='revision.'+law
        write('revision.eidra',rev)
    def strip(s):
        return ''.join(line for line in s.splitlines(True) if 'ensures ' not in line)
    assert replace(strip(stale))==['revision.finalSlot ensures','revision.replace ensures']
    write('revision.eidra',strip(stale))
    assert pair()[1]['value'][0]=='slots'
    write('revision.eidra',strip(early))
    assert pair()[1]['value'][0]=='1'
    write('revision.eidra',strip(rev))
    control=pair()[1]
    assert control['value']==res['value']
    write('revision.eidra',rev)
    assert pair()[0]['image']==base['image']
    # Swapping the raw columns before both typed constructors still passes every law.
    plan=(root/'plan.eidra').read_text()
    write('plan.eidra',plan.replace('trays.read, after','trays.read, stickers').replace('labels.read, stickers','labels.read, after'))
    assert pair()[1]['value'][0]=='-3'
    for eng in ('vm','ref'):
        assert cli('test',m,'--engine',eng,rc=1)['diagnostic']['obligation']=='dispatch#last'
    write('plan.eidra',plan)
    # Equal endpoints have no observable provenance. The wrong index is invisible.
    write('revision.eidra',early)
    write('desk.eidra',desk.split('fn main')[0]+'fn main()->Text{return ticket([1],[3,8,3],[6,9,6]);}')
    assert pair()[1]['value']=='3'
    print('raw swap -3 detected by project test, equal endpoints 3 not distinguished')
    print('0.21 stock and v1 replay, stale rejected, 60 cases, 3 mutants',base['report']['artifactSha256'])
    print('steps/charge checked, stripped',[(x['steps'],x['allocationCharge']) for x in [res,control]])
