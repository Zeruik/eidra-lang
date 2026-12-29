"""Offline admission oracle. Arguments are development and 0.17 bin directories."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new,old=[Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,audit=False,rc=0):
        name='eidra-audit' if audit else 'eidra'
        exe=tool/(name+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:550],p.stderr[:150])
        return json.loads(p.stdout)
    def copy(name):
        for f in Path('examples',name).iterdir():
            (root/f.name).write_bytes(f.read_bytes())
    copy('stationery')
    previous=run('build','checkout.eidrap',tool=old)['data']['entries'][0]['image']
    data=(root/previous).read_bytes()
    assert run('run',previous)['data']==run('run',previous,tool=old)['data']
    (root/previous).unlink()
    current=run('build','checkout.eidrap')['data']['entries'][0]['image']
    assert (root/current).read_bytes()==data
    copy('locker')
    m='rental.eidrap'
    entry=root/'kiosk.eidra'
    library=root/'locker.eidra'
    tariff=library.read_bytes()
    client=root/'ticket.eidra'
    original=client.read_bytes()
    run('project',m,tool=old,rc=1)
    for engine in ['ref','vm']:
        run('test',m,'--engine',engine)
    def link(out):
        run('link',entry.name,'--project',m,'--out',out)
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',image)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return image,vm['value']
    image,result=pair()
    assert result==['20','size','hours','1440','number','columns','120']
    assert run('run',image,tool=old,rc=1)['diagnostic']['code']=='E3200'
    # Exhaust the test grid, not the language. Fee oracle is a lookup table.
    requests=[(s,h) for s in range(0,5) for h in range(0,26)]
    def expected(limit):
        prices={1:20,2:40,3:60}
        return ['size' if s not in prices else 'hours' if not 1<=h<=limit else str(prices[s]*h) for s,h in requests]
    src=entry.read_text(encoding='utf8')
    start=src.index('[',src.index('let requests'))
    end=src.index(']',start)+1
    entry.write_bytes((src[:start]+json.dumps([f'{s},{h}' for s,h in requests])+src[end:]).encode())
    assert pair()[1]==expected(24)
    link('before.eidra')
    def verify(file,target):
        receipt=file+'.receipt.json'
        r=run('verify',file,'--function',target,'--out',receipt)
        assert r['status']=='proved-in-subset'
        assert run(file,target,receipt,audit=True)['receiptSha256']==r['data']['receiptSha256']
        return r['data']['receiptSha256']
    oldhash=verify('before.eidra','locker.fee')
    assert run('verify','before.eidra','--function','ticket.issue',rc=3)['status']=='proof_unknown'
    library.write_bytes(tariff.replace(b'1..24',b'1..12'))
    changed=pair()[1]
    assert changed==expected(12) and sum(x!=y for x,y in zip(changed,expected(24)))==36
    link('after.eidra')
    assert run('after.eidra','locker.fee','before.eidra.receipt.json',audit=True,rc=1)['diagnostic']['code']=='E4100'
    assert verify('after.eidra','locker.fee')!=oldhash
    assert client.read_bytes()==original
    library.write_bytes(tariff)
    assert pair()[1]==expected(24)
    # A copied 24-hour guard admits a stale call after the provider shrinks.
    client.write_bytes(original.replace(b'try cents = admit(-> locker.fee, size, hours);',
        b'if size < 1 || size > 3 { fail "domain_1"; } if hours < 1 || hours > 24 { fail "domain_2"; } let cents = locker.fee(size, hours);'))
    assert pair()[1]==expected(24)
    library.write_bytes(tariff.replace(b'1..24',b'1..12'))
    for engine in ['vm','ref']:
        d=run('run',entry.name,'--project',m,'--engine',engine,rc=1)['diagnostic']
        assert d['code']=='E2100' and d['obligation']=='locker.fee#domain.hours'
    client.write_bytes(original)
    library.write_bytes(tariff.replace(b'return size * hours * 20;',b'return size * hours * 21;'))
    link('bad.eidra')
    failure=run('verify','bad.eidra','--function','locker.fee',rc=1)
    assert failure['data']['counterexample']['call']=='locker.fee(1, 1)',failure
    library.write_bytes(tariff)
    # Restoring a direct call traps on the first invalid row.
    client.write_bytes(original.replace(b'try cents = admit(-> locker.fee, size, hours);',b'let cents = locker.fee(size, hours);'))
    run('project',m)
    for engine in ['vm','ref']:
        d=run('run',entry.name,'--project',m,'--engine',engine,rc=1)['diagnostic']
        assert d['code']=='E2100' and d['obligation']=='locker.fee#domain.size'
    client.write_bytes(original)
    for altered,code in [(tariff.replace(b'in 1..3',b'').replace(b'in 1..24',b''),'E1329'),
                         (tariff.replace(b'fn fee',b'task fee'),'E1401'),
                         (tariff.replace(b'expose fee;',b'expose other;').replace(b'module locker {',b'module locker { fn other()->Int{return 0;}'),'E1603')]:
        library.write_bytes(altered)
        err=run('project',m,rc=1)
        assert err['diagnostic']['code']==code and err['data']['unit']=='ticket',err
    print('Admission OK: 130 cases per range, 36 changed, restored, E4100, strict E2100, visibility and effect checks, old EIB identical')
