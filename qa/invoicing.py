"""Offline invoice oracle. Pass the development bin directory."""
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
    for f in Path('examples/invoicing').glob('*.eidra*'):
        (root/f.name).write_bytes(f.read_bytes())
    m='bills.eidrap'
    entry=root/'counter.eidra'
    caller=root/'billing.eidra'
    owner=root/'amounts.eidra'
    counter,body,source=[p.read_bytes() for p in (entry,caller,owner)]
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',image)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm['value']
    assert pair()==['275/3','negative_price','excess_credit','domain_1','0/0']
    for eng in ['ref','vm']:
        run('test',m,'--engine',eng)
    def link(dst):
        run('link',entry.name,'--project',m,'--out',dst)
    link('before.eidra')
    def receipt(src,out):
        r=run('verify',src,'--function','packs','--out',out)
        assert r['status']=='proved-in-subset'
        assert r['data']['rule']=='finite-int-bool/1' and r['data']['visited']==r['data']['admissible']==501
        h=r['data']['receiptSha256']
        assert run(src,'packs',out,audit=True)['receiptSha256']==h
        return h
    first=receipt('before.eidra','old.receipt.json')
    for fn in ['amounts.price','billing.invoice','billing.discount']:
        assert run('verify','before.eidra','--function',fn,rc=3)['status']=='proof_unknown'
    def preview(data,rc):
        (root/'trial.eidra').write_bytes(data)
        r=run('project',m,'--replace','amounts=trial',rc=rc)['data']
        assert r['behavior']=='unknown' and owner.read_bytes()==source and caller.read_bytes()==body
        return r
    mismatch=source.replace(b'Result<Price>',b'Result<Credit>').replace(b'wrap(-> Price, cents)',b'wrap(-> Credit, cents)')
    plan=preview(mismatch,1)
    assert plan['changes'][0]['changes']==['return-type'] and plan['changes'][0]['symbol']=='amounts.price'
    rejected=plan['entries'][0]
    assert rejected['unit']=='billing' and rejected['diagnostic']['code']=='E1301',rejected
    limit=source.replace(b'cents > 500',b'cents > 300')
    plan=preview(limit,0)
    assert not plan['changes'] and plan['entries'][0]['evidence']=='stale'
    owner.write_bytes(limit)
    assert pair()[0]=='price_limit'
    link('after.eidra')
    stale=run('after.eidra','packs','old.receipt.json',audit=True,rc=1)
    assert stale['diagnostic']['code']=='E4101'
    assert receipt('after.eidra','new.receipt.json')!=first
    owner.write_bytes(source)
    for old,new,code,expected in [
        (b'gross = gross, credit = credit',b'gross = credit, credit = gross','E1301',b'credit'),
        (b'return admit(-> amounts.voucher, cents = cents);',b'succeed wrap(-> amounts.Credit, cents);','E1334',b'amounts.Credit'),
        (b'try credit = discount(coupon);',b'let n = unwrap(-> amounts.Price, gross); try credit = discount(coupon);','E1334',b'amounts.Price')]:
        raw=body.replace(old,new).replace(b'try cents =','let note = "🌠元"; try cents ='.encode())
        caller.write_bytes(raw)
        r=run('project',m,rc=1)
        d=r['diagnostic']
        assert d['code']==code and r['data']['unit']=='billing' and r['data']['unitSha256']==hashlib.sha256(raw).hexdigest()
        assert raw[d['span']['start']:d['span']['end']]==expected,d
    caller.write_bytes(body)
    grid=[(str(x),str(y)) for x in [-1,0,1,2,99,100,101,199,200,201,300,499,500,501,'','01','bad']
          for y in [-1,0,1,99,100,101,199,200,201,'','01','bad']]
    def expected(x,y):
        if x=='': return 'empty'
        if x in ('bad','01'): return 'syntax'
        gross=int(x)
        if gross<0: return 'negative_price'
        if gross>500: return 'price_limit'
        if y=='': return 'empty'
        if y in ('bad','01'): return 'syntax'
        credit=int(y)
        if not 0<=credit<=200: return 'domain_1'
        if credit>gross: return 'excess_credit'
        due=gross-credit
        return f'{due}/{len(range(0,due,100))}'
    a=counter.index(b'[line(')
    b=counter.index(b']',a)
    rows=','.join(f'line("{x}", "{y}")' for x,y in grid).encode()
    entry.write_bytes(counter[:a+1]+rows+counter[b:])
    assert pair()==[expected(x,y) for x,y in grid]
    entry.write_bytes(counter)
    caller.write_bytes(body.replace(b'readInt(total)',b'readInt(coupon)').replace(b'discount(coupon)',b'discount(total)'))
    assert pair()[0]=='domain_1'
    for eng in ['ref','vm']:
        assert run('test',m,'--engine',eng,rc=1)['diagnostic']['obligation']=='invoices#standard'
    print('Invoices OK',len(grid),'cases, role change rejected, unchanged signature stale E4101, forbidden conversions, wrong raw inputs, proof_unknown')
