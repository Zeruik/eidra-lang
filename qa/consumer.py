"""Offline end-to-end projection oracle and priority counterexample."""
import hashlib, json, os, subprocess, sys, tempfile
from itertools import product
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")
tools = Path(sys.argv[1]).resolve()
examples = Path('examples/returns')
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    def cli(*args, audit=False, rc=0):
        name = 'eidra-audit' if audit else 'eidra'
        cmd = [tools/(name+('.exe' if os.name=='nt' else '')), *args]
        if not audit:
            cmd.append('--json')
        p = subprocess.run(cmd, cwd=root, timeout=20, capture_output=True)
        assert p.returncode==rc, (args,p.stdout[:600],p.stderr[:200])
        return json.loads(p.stdout)

    def put(name,src):
        (root/(name+'.eidra')).write_bytes(src.encode())
    def issue(src,target,out):
        file = out+'.receipt.json'
        report = cli('verify',src,target_flag,target,'--out',file)
        assert report['status']=='proved-in-subset'
        raw = (root/file).read_bytes()
        digest = hashlib.sha256(raw).hexdigest()
        assert cli(src,target,file,audit=True)['receiptSha256']==digest==report['data']['receiptSha256']
        return json.loads(raw), digest

    target_flag, name, child = '--function','routing.review','deposit.refund'
    for unit in ('deposit','queue','routing'):
        put(unit,(examples/(unit+'.eidra')).read_text(encoding='utf8'))
    src = 'linked.eidra'
    cli('link','queue.eidra','--units','routing,deposit','--out',src)
    cli('compile',src)
    for file,engine in [(src,'ref'),('linked.eib','vm')]:
        data = cli('run',file,'--engine',engine)['data']
        assert data['value']==3 and data['output']=='review 2\nreview 4\nreview 5\n'
        cli('test',file,'--engine',engine)
    leaf,sha = issue(src,child,'leaf')
    rec,digest = issue(src,name,'review')
    assert rec['rule']=='finite-consumer/1'
    expected,indices=[],[]
    keys = list(product(range(-1,32), range(21), (False,True)))
    lookup = {key:i for i,key in enumerate(keys)}
    for n,day,bad,held in product(range(21),range(-1,32),(False,True),(False,True)):
        indices.append(-1 if day<0 else lookup[day,n,bad])
        if day<0: expected.append('-')
        elif n==0: expected.append('false')
        elif day==31: expected.append('true')
        elif not held: expected.append('false')
        else: expected.append(str(bad or n>=10).lower())
    assert rec['rows']==expected and rec['admissible']==2688
    assert rec['dependency']==dict(function=child,receiptSha256=sha,indices=indices)
    print('consumer',digest,'review',expected.count('true'),'skip',expected.count('false'),'excluded',expected.count('-'))
    base = (root/src).read_text(encoding='utf8')
    for i,(before,after,call) in enumerate([
        ('cents >= 250','cents > 250','routing.review(10, 0, false, true)'),
        ('requires dated: days >= 0;\n    ensures queue','ensures queue','routing.review(0, -1, false, false)')]):
        put('bad',base.replace(before,after))
        r=cli('verify','bad.eidra',target_flag,name,rc=1)
        assert r['data']['counterexample']['call']==call
        f='case'+str(i)
        cli('replay','bad.eidra',target_flag,name,'--out',f+'.eidra')
        cli('compile',f+'.eidra')
        for suffix,engine in [('.eidra','ref'),('.eib','vm')]:
            assert cli('test',f+suffix,'--engine',engine,rc=1)['diagnostic']['code']=='E2101'
    put('unsupported',base.replace('refund(days, cups','refund(days+0, cups'))
    assert cli('verify','unsupported.eidra',target_flag,name,rc=3)['status']=='proof_unknown'
    put('repriced',base.replace('25 * cups','26 * cups').replace('cups * 25','cups * 26'))
    priced,_ = issue('repriced.eidra',name,'newprice')
    assert priced['rows']==expected and priced['dependency']['receiptSha256']!=sha
    assert cli('repriced.eidra',name,'review.receipt.json',audit=True,rc=1)['diagnostic']['code']=='E4100'
    # Deliberately change both implementation and specification. Compare all rows.
    a,b,c = [base.index(x) for x in ['        if cups == 0','        if days > 30','        if damaged']]
    swapped = base[:a]+base[b:c]+base[a:b]+base[c:]
    swapped = swapped.replace('cups == 0 && code','cups == 0 && days <= 30 && code').replace('cups > 0 && days > 30','days > 30')
    put('swapped',swapped)
    other,_ = issue('swapped.eidra',child,'newleaf')
    diffs=[(key,x,y) for key,x,y in zip(keys,leaf['rows'],other['rows'],strict=True) if x!=y]
    assert diffs==[((31,0,d),'error(empty)','error(late)') for d in (False,True)]
    failure=cli('verify','swapped.eidra',target_flag,name,rc=1)
    assert failure['data']['counterexample']['call']=='routing.review(0, 31, false, false)'
    print('priority changes',diffs,'consumer failure',failure['data']['counterexample']['call'])
