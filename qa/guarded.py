"""Print shop CLI acceptance. Pass the development bin directory and the trusted 0.10 bin directory."""
import json, os, sys, subprocess, tempfile
from pathlib import Path
from itertools import product

if not __debug__:
    raise SystemExit("Assertions required")
new,old = [Path(a).resolve() for a in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    def run(*args, tool=new, audit=False, rc=0):
        stem = 'eidra-audit' if audit else 'eidra'
        exe = tool/(stem+('.exe' if os.name=='nt' else ''))
        r = subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=15)
        assert r.returncode==rc,(args,r.stdout[:500],r.stderr)
        return json.loads(r.stdout)
    for unit in Path('examples/printshop').glob('*.eidra'):
        (root/unit.name).write_bytes(unit.read_bytes())
    src='shop.eidra'
    run('link','batch.eidra','--units','dispatch,invoice,tariff','--out',src)
    for tool,file in [(old,'old.eib'),(new,'new.eib')]:
        run('compile',src,'--out',file,tool=tool)
    assert (root/'old.eib').read_bytes()==(root/'new.eib').read_bytes()
    for tool,file,engine in [(new,src,'ref'),(new,'old.eib','vm'),(old,'new.eib','vm')]:
        r=run('run',file,'--engine',engine,tool=tool)['data']
        assert r['value']==99 and r['output']=='split 11\nsplit 12\n'
    def issue(target,out,tool=new):
        result=run('verify',src,'--function',target,'--out',out,tool=tool)
        if target in ('invoice.charge','dispatch.split'):
            c = result['data']['coverage']
            assert c == dict(excluded=4 if target=='invoice.charge' else 0,bypassed=28 if target=='invoice.charge' else 2,called=24)
        run(src,target,out,audit=True)
        return json.loads((root/out).read_bytes())
    issue('tariff.price','old.receipt.json',old)
    issue('tariff.price','new.receipt.json')
    assert (root/'old.receipt.json').read_bytes()==(root/'new.receipt.json').read_bytes()
    for name in ['invoice.charge','dispatch.split']:
        out=name+'.receipt.json'
        rec=issue(name,out)
        assert rec['rule']=='finite-guarded/1'
        run(src,name,out,tool=old,audit=True,rc=1)
        pairs=[]
        for (n,color,free) in product(range(-1 if name=='invoice.charge' else 0,13),[False,True],[False,True] if name=='invoice.charge' else [False]):
            if n<0: pairs.append(('-',-1));continue
            skip=free or not n
            cents=0 if skip else -1 if n>10 else 5+n*(8 if color else 3)
            pairs.append((str(cents) if name=='invoice.charge' else str(n>10).lower(),-2 if skip else 2*n+color))
        assert list(zip(rec['rows'],rec['dependency']['indices'],strict=True))==pairs
        print(name,len(pairs),'rows, bytes',(root/out).stat().st_size)
    before=(root/src).read_text(encoding='utf8')
    for i,(change,call) in enumerate([('if proof','invoice.charge(0, false, false)'),('if true','invoice.charge(1, false, false)')]):
        bad='bad'+str(i)+'.eidra'
        (root/bad).write_bytes(before.replace('if proof || pages == 0',change).encode())
        r=run('verify',bad,'--function','invoice.charge',rc=1)
        assert r['data']['counterexample']['call']==call
        reg='reg'+str(i)
        run('replay',bad,'--function','invoice.charge','--out',reg+'.eidra')
        run('compile',reg+'.eidra')
        for suffix,engine in [('.eidra','ref'),('.eib','vm')]:
            d=run('test',reg+suffix,'--engine',engine,rc=1)['diagnostic']
            assert d['code']=='E2101'
            print(call,engine,d['obligation'])
