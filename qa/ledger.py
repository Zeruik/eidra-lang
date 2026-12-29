"""Offline movement oracle. Pass the development bin directory."""
import json, os, subprocess, sys, tempfile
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
    for f in Path('examples/ledger').glob('*.eidra*'):
        (root/f.name).write_bytes(f.read_bytes())
    m='ledger.eidrap'
    entry=root/'desk.eidra'
    lines=root/'lines.eidra'
    src=lines.read_bytes()
    owner=root/'flow.eidra'
    original=owner.read_bytes()
    desk=entry.read_bytes()
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',image)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm['value']
    assert pair()==['5','-7','negative']
    for engine in ('ref','vm'):
        run('test',m,'--engine',engine)
    def link(name):
        run('link',entry.name,'--project',m,'--out',name)
    link('before.eidra')
    for fn in ('flow.classify','lines.parse','batch.load','report'):
        assert run('verify','before.eidra','--function',fn,rc=3)['status']=='proof_unknown'
    receipt='limit.receipt.json'
    r=run('verify','before.eidra','--function','shortage','--out',receipt)['data']
    assert r['rule']=='finite-int-bool/1' and r['visited']==41
    assert run('before.eidra','shortage',receipt,audit=True)['receiptSha256']==r['receiptSha256']
    def preview(data,rc):
        (root/'trial.eidra').write_bytes(data)
        p=run('project',m,'--replace','lines=trial',rc=rc)['data']
        assert p['behavior']=='unknown' and lines.read_bytes()==src and entry.read_bytes()==desk
        return p
    swapped=src.replace(b'movement: movement',b'movement: record(received: movement.shipped, shipped: movement.received)')
    d=preview(swapped,1)['entries'][0]['diagnostic']
    assert d['code']=='E1301' and 'value.movement.received' in d['message'],d
    changed=swapped.replace(b'flow.Movement',b'Record(received: flow.Outgoing, shipped: flow.Incoming)')
    p=preview(changed,1)
    item=p['entries'][0]
    assert item['unit']=='batch' and 'value.received' in item['diagnostic']['message'],item
    assert p['changedTypes'] and p['changes'][0]['changes']==['return-type'],p
    print('Replacement',p['changedTypes'],item['unit'],item['diagnostic']['message'])
    owner.write_bytes(original.replace(b'export type Movement',b'type Movement'))
    assert run('check',entry.name,'--project',m,rc=1)['diagnostic']['code']=='E1212'
    owner.write_bytes(original)
    wrong=src.replace(b'classify(received, shipped)',b'classify(shipped, received)')
    p=preview(wrong,0)
    assert not p['changes'] and p['entries'][0]['evidence']=='stale'
    lines.write_bytes(wrong)
    assert pair()==['-5','7','negative']
    for engine in ('ref','vm'):
        assert run('test',m,'--engine',engine,rc=1)['diagnostic']['obligation']=='ledger#tea'
    link('after.eidra')
    assert run('after.eidra','shortage',receipt,audit=True,rc=1)['diagnostic']['code']=='E4101'
    lines.write_bytes(src)
    # Compare by SKU, including an unrelated row, repeated keys and a later malformed field.
    grid=[(a,b) for a in (-1,0,1,7,999,1000) for b in (-1,0,2,8,999,1000)]
    def expected(a,b):
        if min(a,b)<0: return 'negative'
        if max(a,b)>999: return 'limit'
        return str(a-b+2)
    cases=[f'formatNet(["A|{a}|{b}", "B|19|1", "A|3|1"])' for a,b in grid]
    cases+=['formatNet(["A|0|0","missing"])','formatNet(["A|x|0","A|-1|2"])']
    entry.write_bytes(desk.split(b'fn main')[0]+b'fn formatNet(raw:List<Text>)->Text{return match(report(raw,"A"),.ok(n)->text(n),.err(e)->e);}\nfn main()->List<Text>{return ['+','.join(cases).encode()+b'];}')
    assert pair()==[expected(a,b) for a,b in grid]+['columns','syntax']
    print(len(cases),'independent batches, 41 scalar inputs audited, stale E4101, raw swap ledger#tea, four proof_unknown')
