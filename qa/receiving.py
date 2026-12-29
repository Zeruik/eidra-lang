"""Offline black-box checks with a trusted 0.21 and current build."""
from pathlib import Path
import hashlib,itertools,json,os,subprocess,sys,tempfile

if not __debug__: raise SystemExit('Assertions required')
old,new=[Path(x).resolve() for x in sys.argv[1:]]
name='policy.reconcile'
manifest='receiving.eidrap'
with tempfile.TemporaryDirectory(dir='.local',prefix='鍏ュ簱 ') as td:
    root=Path(td)
    def cli(*args,rc=0,audit=False,tool=new):
        exe=tool/(('eidra-audit' if audit else 'eidra')+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=30)
        assert p.returncode==rc,(args,rc,p.returncode,p.stdout[:400],p.stderr[:120])
        return json.loads(p.stdout)
    def write(f,s):
        (root/f).write_bytes(s.encode())
    for f in Path('examples/receiving').glob('*.eidra*'):
        (root/f.name).write_bytes(f.read_bytes())
    src=(root/'policy.eidra').read_text()
    desk=(root/'desk.eidra').read_text()
    def link(out):
        cli('link','desk.eidra','--project',manifest,'--out',out)
    link('base.eidra')
    receipt='base.receipt.json'
    report=cli('verify','base.eidra','--function',name,'--out',receipt)['data']
    assert report['status']=='proved-in-subset' and report['rule']=='finite-role-selector/1'
    data=(root/receipt).read_bytes()
    assert report['receiptSha256']==hashlib.sha256(data).hexdigest()
    cli('base.eidra',name,receipt,audit=True,tool=old,rc=1)
    assert cli('base.eidra',name,receipt,audit=True)['status']=='accepted'
    rows=json.loads(data)['rows']
    alphabet=['ok(0)','ok(1)','error(a)','error(b)']
    expected=[]
    for a,b,lock in itertools.product(alphabet,alphabet,[False,True]):
        invalid=a.startswith('error')
        expected.append('-' if lock and invalid else a if lock or invalid else b)
    assert rows==expected and len(rows)==32 and rows.count('-')==8
    assert report['admissible']==24 and report['selector']==dict(helper='policy.select',alphabet=alphabet)
    for key in [b'policy.select',b'error(a)',b'"-"',b'policy.reconcile#ready']:
        (root/'bad.receipt.json').write_bytes(data.replace(key,b'?',1))
        assert cli('base.eidra',name,'bad.receipt.json',audit=True,rc=1)['diagnostic']['code']=='E4100'
    for target in ('policy.select','intake.balance'):
        assert cli('verify','base.eidra','--function',target,rc=3)['status']=='proof_unknown'
    def pair():
        row=cli('build',manifest)['data']['entries'][0]
        assert {x['role'] for x in row['report']['roleInstances']}=={'cartons.Count','inserts.Count'}
        ref=cli('run','desk.eidra','--project',manifest,'--engine','ref')['data']
        vm=cli('run',row['image'])['data']
        assert ref.pop('engine')=='ref' and vm.pop('engine')=='vm' and ref==vm
        return vm,row['report']['artifactSha256']
    result,digest=pair()
    assert result['value']==['2','4','cartons_low','inserts_high']
    print('selector receipt',report['receiptSha256'],'image',digest,'steps',result['steps'],'charge',result['allocationCharge'])
    # Independent business model. Constructor errors are outside the abstract alphabet.
    def quantity(a,b,label,lock):
        for x in ([a] if lock else [a,b]):
            if x<0:return label+'_low'
            if x>500:return label+'_high'
        return a if lock else b
    def oracle(a,b,c,d,lock):
        left=quantity(a,b,'cartons',lock)
        right=quantity(c,d,'inserts',lock)
        if lock and (isinstance(left,str) or isinstance(right,str)):return 'invalid_lock'
        if isinstance(left,str):return left
        if isinstance(right,str):return right
        return str(right-left)
    cases=list(itertools.product([-1,2,500],[0,501],[3,501],[-1,4,500],[False,True]))
    calls=','.join('report('+','.join(json.dumps(x) for x in args)+')' for args in cases)
    write('desk.eidra',desk.split('fn main')[0]+'fn main()->List<Text>{return ['+calls+'];}')
    assert pair()[0]['value']==[oracle(*args) for args in cases]
    write('desk.eidra',desk)
    def review(variant,rc):
        write('trial.eidra',variant)
        args=('review',manifest,'--replace','policy=trial','--function','desk:'+name)
        d=cli(*args,rc=rc)['data']
        assert cli(*args,'--expect',d['reportSha256'],rc=rc)['data']['matchesExpected']
        e=d['evidence']
        assert e['impact']['accepted'] and not e['impact']['changes']
        assert e['baselineReceiptOnCandidate']=='rejected' and e['behaviorEquivalent']==e['contractImplication']=='unknown'
        assert e['before']['finite']['receiptSha256']==report['receiptSha256']
        assert (root/'policy.eidra').read_text()==src
        return e
    benign=review(src+'\n',0)
    assert benign['replayDiagnostic']['code']=='E4101'
    weak=review(src.replace('result == patch','result == result'),0)
    assert weak['impact']['contractEdits']==['policy.reconcile ensures']
    variants=[
        (src.replace('return newer;', 'return older;'),'ok(0), ok(1), false','revise'),
        (src.replace('try a = base;\n        try b = patch;', 'try b = patch;\n        try a = base;'),'error(a), error(b), false','keep'),
        (src.replace('if locked {','if locked && isOk(patch) {'),'ok(0), error(a), true','keep')]
    for i,(variant,row,clause) in enumerate(variants):
        e=review(variant,1)
        assert not e['impact']['contractEdits']
        after=e['after']
        assert after['finite']['status']=='counterexample'
        assert after['finite']['counterexample']['call']==name+'('+row+')'
        if i==2:
            assert all(x['exit']==0 for x in after['projectTests'])
        print(row,clause,'project exits',[x['exit'] for x in after['projectTests']])
        # Remove other tests so the generated row is the only possible failure.
        write('desk.eidra',desk.split('test receiving')[0])
        write('policy.eidra',variant)
        linked='trial'+str(i)+'.eidra'
        link(linked)
        sample='case'+str(i)+'.eidra'
        cli('replay',linked,'--function',name,'--out',sample)
        for engine in ('ref','vm'):
            d=cli('test',sample,'--engine',engine,rc=1)['diagnostic']
            assert d['code']=='E2101' and d['obligation']==name+'#'+clause
        write('policy.eidra',src)
        write('desk.eidra',desk)
    # If the maintainer weakens the requirement too, both layers can miss the bug.
    weakened=variants[-1][0].replace('result == base','result == result')
    evidence=review(weakened,0)
    assert evidence['impact']['contractEdits']==['policy.reconcile ensures']
    assert evidence['after']['finite']['status']=='proved-in-subset'
    assert all(x['exit']==0 for x in evidence['after']['projectTests'])
    write('policy.eidra',weakened)
    write('desk.eidra',desk.split('fn main')[0]+'fn main()->List<Text>{return [report(2,501,3,4,true)];}')
    observed=pair()[0]['value'][0]
    want=oracle(2,501,3,4,True)
    assert observed=='cartons_high' and want=='1'
    print('weakened contract and project tests passed, oracle expected',want,'observed',observed)
    print(len(cases),'business cases, 32 representative rows, three independently checked failures')
