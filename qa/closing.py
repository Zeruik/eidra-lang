"""Run with the current trusted bin directory and the prior role-list checkpoint."""
from pathlib import Path
import hashlib,itertools,json,os,re,subprocess,sys,tempfile

if not __debug__: raise SystemExit("Assertions required")
new,prior=[None if x=='--current-only' else Path(x).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for x in sys.argv[1:]]
if new is None: raise SystemExit('Current bin directory required')
if prior is None: print('Explicit current-only run. Skipping intermediate dev compatibility.')
with tempfile.TemporaryDirectory(dir='.local',prefix='结算 ') as tmp:
    root=Path(tmp)
    def cli(*args,rc=0,exe=new):
        p=subprocess.run([exe,*args,'--json'],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:640],p.stderr[:120])
        return json.loads(p.stdout)
    m='closing.eidrap'
    def pair():
        image=cli('build',m)['data']['entries'][0]['image']
        vm=cli('run',image)['data']
        ref=cli('run','desk.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm,root/image
    for f in Path('examples/closing').glob('*.eidra*'):
        (root/f.name).write_bytes(f.read_bytes())
    for name in ['counts.eidra','intake.eidra']:
        assert (root/name).read_bytes()==Path('examples/returnsbin',name).read_bytes()
    caller=root/'settle.eidra'
    target=root/'batch.eidra'
    desk=root/'desk.eidra'
    code=caller.read_bytes()
    generic=target.read_bytes()
    original=desk.read_bytes()
    expected=['325','excess_damage','row_3_range','row_2_syntax']
    r,image=pair()
    assert r['value']==expected
    saved=image.read_bytes()
    if prior is not None: assert cli('check',desk.name,'--project',m,exe=prior,rc=1)['diagnostic']['code']=='E1100'
    if prior is not None: assert cli('run',image.name,exe=prior,rc=1)['diagnostic']['code']=='E3200'
    cli('link',desk.name,'--project',m,'--out','joined.eidra')
    for fn in ('batch.close','batch.append','settle.refund'):
        proof=cli('verify','joined.eidra','--function',fn,rc=3)
        assert proof['status']=='proof_unknown'
        if fn.startswith('batch.'):assert 'role-polymorphic' in str(proof)
    for eng in ('ref','vm'):
        cli('test',m,'--engine',eng)
    # Change the patch role after classification. The error belongs to the caller.
    wrong=code.replace(b'counts.returned',b'counts.damaged')
    caller.write_bytes(wrong)
    bad=cli('build',m,rc=1)
    d=bad['diagnostic']
    assert d['code']=='E1301' and 'value.ok' in d['message'] and bad['data']['unit']=='settle',bad
    assert wrong[d['span']['start']:d['span']['end']]==b'counts.damaged(len(incoming) + 1, late)'
    assert image.read_bytes()==saved and cli('run',image.name)['data']['value']==expected
    # Before classification both amounts are text. This compiles but miscredits.
    caller.write_bytes(code.replace(b'1, late)',b'1, loss)').replace(b'1, loss));\n        let',b'1, late));\n        let'))
    assert pair()[0]['value'][0]=='225'
    for eng in ('ref','vm'):
        assert cli('test',m,'--engine',eng,rc=1)['diagnostic']['obligation']=='closing#refund'
    caller.write_bytes(code)
    assert pair()[1].read_bytes()==saved
    # Explicit source duplication as a control. Keep identical bodies and postconditions.
    body=generic.split(b'module batch {',1)[1].rsplit(b'}',1)[0].replace(b'<T: role>',b'')
    def concrete(role):
        return re.sub(rb'\bT\b',b'counts.'+role,body)
    header=b'edition 1;\nimport counts;\nexpose close;\n'
    single=header+b'module batch {'+concrete(b'Returned')+b'}\n'
    (root/'trial.eidra').write_bytes(single)
    plan=cli('project',m,'--replace','batch=trial',rc=1)['data']
    assert 'role-parameter' in plan['changes'][0]['changes'] and plan['behavior']=='unknown',plan
    assert plan['entries'][0]['unit']=='settle' and plan['entries'][0]['diagnostic']['code']=='E1301'
    assert target.read_bytes()==generic
    (root/'trial.eidra').write_bytes(generic.replace(b'len(xs) >= 4096',b'len(xs) >= 2'))
    plan=cli('review',m,'--replace','batch=trial','--function','desk:batch.close',rc=1)['data']['evidence']
    assert plan['impact']['accepted'] and not plan['impact']['changes']
    assert plan['impact']['entries'][0]['evidence']=='stale' and plan['after']['finite']['status']=='proof_unknown'
    assert all(t['diagnostic']['obligation']=='closing#refund' for t in plan['after']['projectTests'])
    assert target.read_bytes()==generic
    duplicate=header+b'expose closeLoss;\nmodule batch {'+concrete(b'Returned')+concrete(b'Damaged').replace(b'append',b'appendLoss').replace(b'close',b'closeLoss')+b'}\n'
    dual=code.replace(b'batch.close(intake.faults',b'batch.closeLoss(intake.faults')
    target.write_bytes(duplicate)
    caller.write_bytes(dual)
    other,large=pair()
    assert other==r
    if prior is not None: assert cli('run',large.name,exe=prior)['data']['value']==expected
    print('shared/duplicated source bytes',len(generic)+len(code),len(duplicate)+len(dual),'image bytes',len(saved),large.stat().st_size,'steps',r['steps'],'charge',r['allocationCharge'])
    values=['0','1','11','12','500','501','-1','bad','01','']
    grid=list(itertools.product(values,repeat=2))
    def oracle(a,b):
        for i,x in [(3,a),(2,b)]:
            error={'bad':'syntax','01':'syntax','':'empty','-1':'range','501':'range'}.get(x)
            if error:return f'row_{i}_{error}'
        net=11+int(a)-int(b)
        return 'excess_damage' if net<0 else str(net*25)
    calls=','.join(f'ticket("{a}","{b}")' for a,b in grid)
    desk.write_bytes(original.split(b'fn main')[0]+('fn main()->List<Text>{return ['+calls+'];}').encode())
    control=pair()[0]
    target.write_bytes(generic)
    caller.write_bytes(code)
    shared=pair()[0]
    assert shared==control and shared['value']==[oracle(*case) for case in grid]
    print(len(grid),'independent pairs, shared image',hashlib.sha256(saved).hexdigest(),'API narrowing, raw reversal and stale helper checked')
