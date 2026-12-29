"""Compare the installed freight validator with independent weight and price tables."""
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
    def copy(folder):
        for f in Path('examples',folder).iterdir():
            (root/f.name).write_bytes(f.read_bytes())
    copy('freight')
    m='freight.eidrap'
    dock=root/'dock.eidra'
    src=dock.read_text()
    run('project',m,tool=old,rc=1)
    run('link','dock.eidra','--project',m,'--out','flat.eidra')
    run('fmt','flat.eidra','--out','pretty.eidra')
    run('fmt','pretty.eidra','--check')
    for name in ['carton.decode','manifest.load','tariff.cents']:
        assert run('verify','flat.eidra','--function',name,rc=3)['status']=='proof_unknown'
    for eng in ['vm','ref']:
        run('test',m,'--engine',eng)
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        vm=run('run',image)['data']
        ref=run('run','dock.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return image,vm
    image,base=pair()
    assert run('build',m)['data']['entries'][0]['status']=='unchanged'
    assert run('run',image,tool=old,rc=1)['diagnostic']['code']=='E3200'
    assert run('run','pretty.eidra')['data']['value']==base['value']
    for eng in ['vm','ref']:
        args=('run','flat.eidra','--engine',eng,'--fuel')
        assert run(*args,str(base['steps']))['data']['output']=='cents 165\n'
        assert run(*args,str(base['steps']-1),rc=1)['diagnostic']['code']=='E2001'
    # Each pair combines a valid or invalid first row with independent second-row outcomes.
    import itertools
    table={'A|1':1,'A|500':500,'纸|501':501,'B|20000':20000,'A|0':'weight','A|20001':'weight',
           'A|x':'syntax','|8':'label','A|':'empty','B|9223372036854775808':'overflow'}
    def oracle(rows,limit):
        weights=[table[x] for x in rows]
        err=next((x for x in weights if isinstance(x,str)),None)
        if not err and sum(weights)>limit:
            err='capacity'
        if err:
            return {'error':err},'reject '+err+'\n'
        price=sum(30+15*(1+(n-1)//500) for n in weights)
        return {'ok':[dict(row=i+1,sku=x.partition('|')[0],grams=weights[i]) for i,x in enumerate(rows)]},f'cents {price}\n'
    cases=list(itertools.product(table,repeat=2))
    answers=[oracle(rows,1001) for rows in cases]
    # Reuse one function so the case matrix does not consume hundreds of local slots.
    template=src[:src.index('task main()')]+'''task check(rows: List<Text>) -> Int {
        let shipment = manifest.load(rows, 1001);
        show match(shipment, .ok(boxes) -> text(boxes[0].grams) + ":" + text(boxes[1].grams), .err(code) -> code);
        show match(tariff.cents(shipment), .ok(n) -> "cents " + text(n), .err(c) -> "reject " + c);
        return 0;
    }
    task main() -> Int { var n=0;
    '''
    dock.write_bytes((template+''.join('set n=check('+json.dumps(rows,ensure_ascii=False)+');\n' for rows in cases)+'return n;}').encode())
    _,matrix=pair()
    expected=''.join((v['error'] if 'error' in v else ':'.join(str(b['grams']) for b in v['ok']))+'\n'+bill for v,bill in answers)
    assert matrix['output']==expected
    for rows in [('纸|501','A|500'),('A|0','B|9223372036854775808'),('B|20000','A|1')]:
        dock.write_bytes(src.replace('["INK|500", "PAD|501", "INK|999"], 2000',json.dumps(rows,ensure_ascii=False)+', 1001').encode())
        _,got=pair()
        assert (got['value'],got['output'])==oracle(rows,1001)
    dock.write_bytes(src.encode())
    lib=root/'carton.eidra'
    lib.write_bytes(lib.read_text().replace('sku: parts[0]','sku: "INK"').encode())
    _,wrong=pair()
    assert wrong['output']==base['output'] and wrong['value']!=base['value']
    for eng in ['vm','ref']:
        d=run('test',m,'--engine',eng,rc=1)['diagnostic']
        assert d['obligation'].endswith('#identity'),d
    print('freight OK',len(cases),'pairs',sum('ok' in v for v,_ in answers),'accepted, identity counterexample at unchanged 165 cents, proof_unknown')
