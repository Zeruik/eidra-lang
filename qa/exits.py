"""Compare the installed cutting planner with a direct prefix calculation."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new, old = [Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    def run(*args, tool=new, rc=0):
        exe = tool/('eidra.exe' if os.name == 'nt' else 'eidra')
        p = subprocess.run([exe, *args, '--json'], cwd=root, capture_output=True, timeout=25)
        assert p.returncode == rc, (args, p.stdout[:550], p.stderr)
        return json.loads(p.stdout)
    for f in Path('examples/cutlist').iterdir():
        (root/f.name).write_bytes(f.read_bytes())
    source = root/'bench.eidra'
    base = source.read_text()
    m = 'work.eidrap'
    def put(s):
        source.write_bytes(s.encode())
    run('project',m,tool=old,rc=1)
    run('link','bench.eidra','--project',m,'--out','flat.eidra')
    run('fmt','flat.eidra','--out','clean.eidra')
    run('fmt','clean.eidra','--check')
    assert run('verify','flat.eidra','--function','order.cost',rc=3)['status']=='proof_unknown'
    for engine in ['vm','ref']:
        run('test',m,'--engine',engine)
    # Independent input table, inclusive prefix sums determine the first blocked row.
    costs = [102,'grade',98,'length',21,3,'shape']
    def oracle(limit):
        sums = [sum(x for x in costs[:k] if isinstance(x,int)) for k in range(1,len(costs)+1)]
        stop = next((i for i,n in enumerate(sums) if n>limit),len(costs))
        bad = [(i+1,x) for i,x in enumerate(costs[:stop]) if isinstance(x,str)]
        return (dict(left=limit-([0]+sums)[stop],hold=int(stop<len(costs)),bad=len(bad),cut=stop-len(bad)),
                ''.join(f'{i} {x}\n' for i,x in bad))
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        vm=run('run',image)['data']
        ref=run('run','bench.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return image,vm
    cases=[220,0,1,101,102,103,199,200,201,221,222,223,224,225,10000]
    for n in cases:
        put(base.replace('], 220);',f'], {n});'))
        image,v=pair()
        assert (v['value'],v['output'])==oracle(n),(n,v)
        if n==220:
            assert run('run',image,tool=old,rc=1)['diagnostic']['code']=='E3200'
            assert run('run','clean.eidra')['data']['value']==v['value']
            assert run('build',m)['data']['entries'][0]['status']=='unchanged'
            for engine in ['vm','ref']:
                args=('run','flat.eidra','--engine',engine,'--fuel')
                assert run(*args,str(v['steps']))['data']['value']==v['value']
                assert run(*args,str(v['steps']-1),rc=1)['diagnostic']['code']=='E2001'
    for mistake in ['hold','bad']:
        put(base.replace('set hold = 1;' if mistake=='hold' else 'set bad = bad + 1;',''))
        for engine in ['vm','ref']:
            r=run('run','bench.eidra','--project',m,'--engine',engine,rc=1)
            assert r['diagnostic']['code']=='E2101' and r['diagnostic']['obligation']=='plan#accounted',r
    put(base.replace('break;', 'continue;'))
    _,wrong=pair()
    assert wrong['value']==dict(cut=3,left=17,hold=1,bad=3)
    assert wrong['output'].endswith('7 shape\n')
    assert (wrong['value'],wrong['output'])!=oracle(220)
    print('cutlist OK',len(cases),'capacities, both exits checked, 220 expected',oracle(220)[0],'wrong policy',wrong['value'])
