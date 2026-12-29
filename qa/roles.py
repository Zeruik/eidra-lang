"""Run from checkout with development bin and trusted 0.18 bin paths."""
from pathlib import Path
import hashlib, json, os, subprocess, sys, tempfile

if not __debug__:
    raise SystemExit('Assertions required')
new,old=[Path(x).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local',prefix='库存 ') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,rc=0):
        p=subprocess.run([tool,*args,'--json'],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:600],p.stderr[:100])
        return json.loads(p.stdout)
    def copy(name):
        for f in Path('examples',name).glob('*.eidra*'):
            (root/f.name).write_bytes(f.read_bytes())
    copy('loans')
    def build(m,tool=new):
        return run('build',m,tool=tool)['data']['entries'][0]['image']
    prior=build('library.eidrap',old)
    image=(root/prior).read_bytes()
    assert run('run',prior)['data']==run('run',prior,tool=old)['data']
    (root/prior).unlink()
    assert (root/build('library.eidrap')).read_bytes()==image
    copy('balance')
    m='stock.eidrap'
    entry=root/'warehouse.eidra'
    owner=root/'quantities.eidra'
    client=entry.read_bytes()
    roles=owner.read_bytes()
    plain=roles.replace(b'distinct Int',b'Int')
    for name in [b'OnHand',b'Reserved']:
        plain=plain.replace(b'wrap(-> '+name+b', n)',b'n')
    plain=plain.replace(b'unwrap(-> OnHand, stock)',b'stock').replace(b'unwrap(-> Reserved, held)',b'held')
    switched=client.replace(b'stock = available, held = committed',b'stock = committed, held = available')
    def pair(tool=new):
        path=build(m,tool)
        vm=run('run',path,tool=tool)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref',tool=tool)['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm
    def check_wrong(tool):
        assert pair(tool)['value']==[17,7,24]
        for eng in ['ref','vm']:
            d=run('test',m,'--engine',eng,tool=tool,rc=1)['diagnostic']
            assert d['obligation']=='reorder#normal'
    owner.write_bytes(plain)
    base=pair(old)
    assert base['value']==[3,13,0] and pair()==base
    trial=root/'trial.eidra'
    trial.write_bytes(roles)
    def preview(rc):
        return run('project',m,'--replace','quantities=trial',rc=rc)['data']
    plan=preview(0)
    changes={row['symbol']:row['changes'] for row in plan['changes']}
    assert changes=={'quantities.free':['parameter-1-type','parameter-2-type'],
                     'quantities.hold':['return-type'],'quantities.shelf':['return-type']},changes
    assert plan['entries'][0]['evidence']=='stale' and plan['behavior']=='unknown'
    assert owner.read_bytes()==plain and entry.read_bytes()==client
    entry.write_bytes(switched)
    rejected=preview(1)['entries'][0]
    assert rejected['unit']=='warehouse' and rejected['diagnostic']['code']=='E1301',rejected
    assert owner.read_bytes()==plain and entry.read_bytes()==switched
    print('API preview: 2 returns, 2 parameters, stale evidence, swapped caller rejected, unchanged input files')
    check_wrong(old)
    check_wrong(new)
    owner.write_bytes(roles)
    for raw,span in [(switched,b'committed'),(switched.replace(b'stock = committed, held = available, target = goal',b'committed, available, goal'),b'committed')]:
        raw=raw.replace(b'return ledger', 'let note = "🌠仓"; return ledger'.encode())
        entry.write_bytes(raw)
        err=run('project',m,rc=1)
        d=err['diagnostic']
        assert err['data']['unit']=='warehouse' and err['data']['unitSha256']==hashlib.sha256(raw).hexdigest()
        assert d['code']=='E1301' and d['message']=='expected quantities.OnHand, found quantities.Reserved',d
        assert raw[d['span']['start']:d['span']['end']]==span
    entry.write_bytes(client)
    result=pair()
    assert result['value']==base['value'] and result['allocationCharge']==base['allocationCharge']
    assert result['steps']==base['steps']+12
    assert run('run',build(m),tool=old,rc=1)['diagnostic']['code']=='E3200'
    run('link',entry.name,'--project',m,'--out','all.eidra')
    assert run('verify','all.eidra','--function','ledger.replenish',rc=3)['status']=='proof_unknown'
    for eng in ['ref','vm']:
        run('test',m,'--engine',eng)
    entry.write_bytes(client.replace(b'shelf(shelf)',b'shelf(pending)').replace(b'hold(pending)',b'hold(shelf)'))
    check_wrong(new)
    # Independently pay down reservations first, then fill the target shelf.
    cases=[(s,p,g) for s in range(6) for p in range(6) for g in range(5)]
    expected=[]
    for s,p,g in cases:
        missing=0
        for _ in range(p+g):
            if s: s-=1
            else: missing+=1
        expected.append(missing)
    a=client.index(b'[order(')
    b=client.index(b']',a)
    entry.write_bytes(client[:a+1]+','.join(f'order({s},{p},{g})' for s,p,g in cases).encode()+client[b:])
    assert pair()['value']==expected
    entry.write_bytes(client.replace(b'order(12,',b'order(-1,'))
    for eng in ['ref','vm']:
        fail=run('run',entry.name,'--project',m,'--engine',eng,rc=1)
        assert fail['diagnostic']['obligation']=='quantities.shelf#nonnegative' and fail['data']['unit']=='quantities'
    print('Stock roles OK',len(cases),'cases, E1301 on labelled and positional swaps, raw classification still fails business test')
    print('Old EIB identical. Steps',base['steps'],result['steps'],'allocation charge',result['allocationCharge'],'proof_unknown')
