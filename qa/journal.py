"""Offline movement oracle. Pass the development bin directory."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
tools=Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local',prefix='账单 ') as tmp:
    root=Path(tmp)
    def run(*args,audit=False,rc=0):
        name='eidra-audit' if audit else 'eidra'
        exe=tools/(name+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:720],p.stderr[:150])
        return json.loads(p.stdout)
    for f in Path('examples/journal').glob('*.eidra*'):
        (root/f.name).write_bytes(f.read_bytes())
    m='journal.eidrap'
    desk=root/'desk.eidra'
    read=lambda name:(root/(name+'.eidra')).read_bytes()
    post,owner,policy=map(read,('posting','counts','policy'))
    def pair():
        img=run('build',m)['data']['entries'][0]['image']
        a=run('run',img)['data']
        b=run('run',desk.name,'--project',m,'--engine','ref')['data']
        assert a.pop('engine')=='vm' and b.pop('engine')=='ref' and a==b
        return a['value']
    assert pair()==['5','r2_c2_negative','r1_c3_limit']
    image=root/run('build',m)['data']['entries'][0]['image']
    saved=image.read_bytes()
    broken=post.replace(b'policy.agrees(i, raw, result)',b'policy.agrees(i, i, result)')
    (root/'posting.eidra').write_bytes(broken)
    failed=run('build',m,rc=1)
    assert failed['diagnostic']['code']=='E1301' and failed['data']['unit']=='posting',failed
    assert failed['data']['unitSha256']==hashlib.sha256(broken).hexdigest()
    assert image.read_bytes()==saved and run('run',image.name)['data']['value']==['5','r2_c2_negative','r1_c3_limit']
    (root/'posting.eidra').write_bytes(post)
    assert (root/run('build',m)['data']['entries'][0]['image']).read_bytes()==saved
    print('repaired image',hashlib.sha256(saved).hexdigest())
    run('link',desk.name,'--project',m,'--out','original.eidra')
    for fn in ('posting.parse','policy.agrees','load','balance','inbound'):
        assert run('verify','original.eidra','--function',fn,rc=3)['status']=='proof_unknown'
    receipt='crates.receipt.json'
    f=run('verify','original.eidra','--function','crates','--out',receipt)['data']
    assert f['visited']==1000 and f['rule']=='finite-int-bool/1'
    assert run('original.eidra','crates',receipt,audit=True)['receiptSha256']==f['receiptSha256']
    def preview(unit,body,rc=1,target='crates',expect=None):
        (root/'trial.eidra').write_bytes(body)
        def snapshot():
            return {p.name:p.read_bytes() for p in root.iterdir()}
        before=snapshot()
        opts=['--expect',expect] if expect else []
        r=run('review',m,'--replace',unit+'=trial','--function','desk:'+target,*opts,rc=rc)
        assert before==snapshot()
        if expect: assert r['data']['matchesExpected']
        e=r['data']['evidence']
        assert e['behaviorEquivalent']==e['contractImplication']=='unknown'
        assert e['impact']['accepted'] and e['impact']['entries'][0]['evidence']=='stale'
        assert all(t['exit']==0 for t in e['before']['projectTests'])
        if target=='crates':
            assert e['baselineReceiptOnCandidate']=='rejected' and e['replayDiagnostic']['code']=='E4101'
            assert e['after']['finite']['admissible']==1000
        else:
            assert e['after']['finite']['status']=='proof_unknown'
        if rc==3: assert all(t['exit']==0 for t in e['after']['projectTests'])
        if rc==1:
            for t in e['after']['projectTests']:
                d=t['diagnostic']
                loc=t['data']['location']
                assert d['code']=='E2101' and d['obligation']=='posting.parse#faithful',d
                assert d['start']=={'line':16,'column':13} and loc['unit']=='posting',loc
                assert loc['unitSha256']==hashlib.sha256(body if unit=='posting' else post).hexdigest()
        return e['impact'],r['data']['reportSha256']
    swap=post.replace(b'classify(received, shipped)',b'classify(shipped, received)')
    p,h=preview('posting',swap)
    assert not p['contractEdits'] and not p['changes']
    preview('posting',swap,expect=h)
    print('swap',h)
    preview('posting',post.replace(b'"2_"',b'"3_"'))
    preview('posting',post.replace(b'number: i',b'number: i + 1'))
    # The net is unchanged. Both inputs are within bounds on the first test.
    preview('counts',owner.replace(b'Incoming, a)',b'Incoming, a + 1)').replace(b'Outgoing, b)',b'Outgoing, b + 1)'))
    strict=policy.replace(b'> 999',b'> 998')
    p,h=preview('policy',strict,target='posting.parse')
    assert not p['contractEdits']
    paths=p['entries'][0]['contractDependencies']
    assert paths['before']==paths['after']=={'count':1,'paths':[{'kind':'ensures','obligation':'posting.parse#faithful','calls':['policy.agrees','policy.expected','policy.issue']}]},paths
    print('policy',h)
    p,_=preview('posting',post.replace(b'policy.agrees(i, raw, result)',b'true'),3,'posting.parse')
    assert p['contractEdits']==['posting.parse ensures']
    # A matched pair of mistakes can pass the public observer. Compare against
    # an owner-local read only in a disposable single-file probe.
    masked=owner.replace(b'Incoming, a)',b'Incoming, b)').replace(b'Outgoing, b)',b'Outgoing, a)')
    masked=masked.replace(b'received: unwrap',b'temp: unwrap').replace(b'shipped: unwrap',b'received: unwrap').replace(b'temp: unwrap',b'shipped: unwrap')
    p,mask_digest=preview('counts',masked,3,'posting.parse')
    assert p['entries'][0]['contractDependencies']['after']['paths'][0]['calls']==['policy.agrees','policy.same','counts.observe']
    assert not p['changes'] and not p['contractEdits']
    print('masked',mask_digest)
    probe=masked.rsplit(b'}',1)[0]+b' fn probe()->Int{let m=classify(9,2);return unwrap(-> Incoming,m.received);}} fn main()->Int{return counts.probe();}'
    (root/'probe.eidra').write_bytes(probe.replace(b'expose classify;',b'').replace(b'expose observe;',b''))
    for engine in ('ref','vm'):
        assert run('run','probe.eidra','--engine',engine)['data']['value']==2
    for engine in ('ref','vm'):
        run('test',m,'--engine',engine)
    def expected(a,b):
        for col,x in enumerate((a,b),2):
            err={'bad':'syntax','01':'syntax','':'empty','-1':'negative','1000':'limit'}.get(x)
            if err:return f'r2_c{col}_{err}'
        return str(2+int(a)-int(b))
    values=('0','12','999','1000','-1','bad','01','')
    grid=[(a,b) for a in values for b in values]
    cases=[f'report(["茶|3|1","茶|{a}|{b}"])' for a,b in grid]
    cases+=['report(["|1|2"])','report(["灯|1|0","bad"])','report(["🌱|9|1","茶|1|7"])']
    desk.write_bytes(desk.read_bytes().split(b'fn main')[0]+('fn main()->List<Text>{return ['+','.join(cases)+'];}').encode())
    assert pair()==[expected(a,b) for a,b in grid]+['r1_c1_sku','r2_c0_width','-6']
    print('journal OK',len(cases),'batches, 5 runtime mutations, stale receipt, 1000 scalar inputs, 5 unknown')
