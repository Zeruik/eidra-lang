"""Pass trusted 0.20 and current bin directories. No network or model."""
from pathlib import Path
import hashlib, itertools, json, os, subprocess, sys, tempfile

if not __debug__:
    raise SystemExit("Assertions required")
old,new=[Path(p).resolve() for p in sys.argv[1:]]
def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

with tempfile.TemporaryDirectory(dir='.local',prefix='退瓶 ') as tmp:
    root=Path(tmp)
    def cli(*args,tool=new,audit=False,rc=0):
        exe=tool/(('eidra-audit' if audit else 'eidra')+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=30)
        assert p.returncode==rc,(args,p.stdout[:600],p.stderr[:200])
        return json.loads(p.stdout)
    def copy(example):
        for p in Path('examples',example).glob('*.eidra*'):
            (root/p.name).write_bytes(p.read_bytes())
    def both(manifest):
        img=cli('build',manifest)['data']['entries'][0]['image']
        data=cli('run',img)['data']
        ref=cli('run','desk.eidra','--project',manifest,'--engine','ref')['data']
        assert data.pop('engine')=='vm' and ref.pop('engine')=='ref' and data==ref
        return data['value'],img
    copy('journal')
    m='journal.eidrap'
    prior=cli('build',m,tool=old)
    assert prior['version']=='0.20.0-alpha.1'
    image=prior['data']['entries'][0]['image']
    digest=sha(root/image)
    assert cli('run',image)['data']==cli('run',image,tool=old)['data']
    assert sha(root/both(m)[1])==digest
    for tool,label in ((old,'prior'),(new,'new')):
        source=label+'.eidra'
        cli('link','desk.eidra','--project',m,'--out',source,tool=tool)
        cli('verify',source,'--function','crates','--out',label+'.receipt.json',tool=tool)
    assert sha(root/'prior.eidra')==sha(root/'new.eidra')
    receipt=root/'prior.receipt.json'
    assert sha(receipt)==sha(root/'new.receipt.json')
    assert json.loads(receipt.read_bytes())['schema']=='eidra.receipt/1'
    for tool in (old,new):
        assert cli('prior.eidra','crates',receipt.name,audit=True,tool=tool)['receiptSha256']==sha(receipt)
    (root/'new.eidra').write_bytes((root/'new.eidra').read_bytes()+b'\n')
    assert cli('new.eidra','crates',receipt.name,audit=True,rc=1)['diagnostic']['code']=='E4101'
    print('journal EIB',digest,'receipt',sha(receipt))
    copy('returnsbin')
    m='depot.eidrap'
    assert cli('check','desk.eidra','--project',m,tool=old,rc=1)['diagnostic']['code']=='E1107'
    value,img=both(m)
    assert value==['250','excess_damage','row_2_range','row_2_syntax']
    assert cli('run',img,tool=old,rc=1)['diagnostic']['code']=='E3200'
    cli('link','desk.eidra','--project',m,'--out','depot.eidra')
    for fn in ('settle.refund','intake.deposits','counts.credit'):
        assert cli('verify','depot.eidra','--function',fn,rc=3)['status']=='proof_unknown'
    base=root/'intake.eidra'
    original=base.read_bytes()
    changed=original.replace(b'counts.returned',b'counts.damaged')
    trial=root/'trial.eidra'
    trial.write_bytes(changed)
    def preview(rc):
        res=cli('project',m,'--replace','intake=trial',rc=rc)['data']
        assert base.read_bytes()==original and res['behavior']=='unknown'
        return res
    d=preview(1)['entries'][0]['diagnostic']
    assert d['code']=='E1301' and 'value.ok[]' in d['message'],d
    trial.write_bytes(changed.replace(b'counts.Receipts',b'counts.Rejects'))
    plan=preview(1)
    row=plan['entries'][0]
    assert plan['changes'][0]['changes']==['return-type']
    assert row['unit']=='settle' and 'value[]' in row['diagnostic']['message'],row
    loc=row['diagnostic']['span']
    assert (root/'settle.eidra').read_bytes()[loc['start']:loc['end']]==b'receipts'
    trial.write_bytes(original+b'\n')
    assert preview(0)['entries'][0]['evidence']=='stale'
    settle=root/'settle.eidra'
    code=settle.read_bytes()
    for engine in ('ref','vm'):
        cli('test',m,'--engine',engine)
    settle.write_bytes(code.replace(b'deposits(incoming)',b'deposits(broken)').replace(b'faults(broken)',b'faults(incoming)'))
    assert both(m)[0][0]=='excess_damage'
    for engine in ('ref','vm'):
        assert cli('test',m,'--engine',engine,rc=1)['diagnostic']['obligation']=='depot#cents'
    settle.write_bytes(code)
    values=['0','1','5','500','501','-1','bad','01','']
    cases=[([a,'2'],[b]) for a,b in itertools.product(values,repeat=2)]
    cases+=[(['2','bad','-1'],['x']),(['500'],['0','0','500']),(['0','0'],['501','bad'])]
    def expected(inputs):
        totals=[]
        for col in inputs:
            total=0
            for i,x in enumerate(col,1):
                error={'bad':'syntax','x':'syntax','01':'syntax','':'empty','-1':'range','501':'range'}.get(x)
                if error:return f'row_{i}_{error}'
                total+=int(x)
            totals.append(total)
        net=totals[0]-totals[1]
        return 'excess_damage' if net<0 else str(net*25)
    desk=root/'desk.eidra'
    expr=','.join('ticket('+json.dumps(a)+','+json.dumps(b)+')' for a,b in cases)
    desk.write_bytes(desk.read_bytes().split(b'fn main')[0]+('fn main()->List<Text>{return ['+expr+'];}').encode())
    assert both(m)[0]==list(map(expected,cases))
    print('depot',len(cases),'streams',sha(root/img),'raw misclassification, checked API change, 3 unknown')
