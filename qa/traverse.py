"""Run from the source root with a new bin directory and the trusted 0.14 bin directory."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new, old = [Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    def run(*args, tool=new, rc=0):
        exe = tool/('eidra.exe' if os.name == 'nt' else 'eidra')
        p = subprocess.run([exe, *args, '--json'], cwd=root, capture_output=True, timeout=20)
        assert p.returncode == rc, (args, p.stdout[:650], p.stderr)
        return json.loads(p.stdout)
    def put(name, body):
        (root/name).write_bytes(body.encode())
    def copy(name):
        for f in Path('examples', name).iterdir():
            (root/f.name).write_bytes(f.read_bytes())
    copy('gallery')
    for tool in [old,new]:
        image = run('build','gallery.eidrap',tool=tool)['data']['entries'][0]['image']
        before = (root/image).read_bytes()
        if tool == old:
            previous = before
            (root/image).unlink()
        else:
            assert before == previous
            assert run('run',image,tool=old)['data']['value'][1]['rail'] == 1120
    copy('dispatchboard')
    m = 'dispatch.eidrap'
    board, rates, parcels = [(root/(n+'.eidra')).read_text() for n in ['board','postage','parcels']]
    run('project',m,tool=old,rc=1)
    run('link','board.eidra','--project',m,'--out','flat.eidra')
    run('fmt','flat.eidra','--out','formatted.eidra')
    run('fmt','formatted.eidra','--check')
    assert run('verify','flat.eidra','--function','postage.quote',rc=3)['status']=='proof_unknown'
    for engine in ['ref','vm']:
        run('test',m,'--engine',engine)
    def execute(rows):
        table = {'A':(180,320),'B':(230,490)}
        cents = []
        errors = []
        for i,(z,w) in enumerate(rows,1):
            reason = 'weight' if w<=0 else 'zone' if z not in table else 'oversize' if w>1000 else ''
            if reason:
                errors.append(f'row {i} {reason}\n')
            else:
                cents.append(table[z][int(w>250)])
        build = run('build',m)['data']['entries'][0]
        image = build['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        assert run('run',image,tool=old,rc=1)['diagnostic']['code']=='E3200'
        vm = run('run',image)['data']
        ref = run('run','board.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        assert vm['value']==dict(accepted=len(cents),rejected=len(errors),cents=sum(cents)),vm
        assert vm['output']==''.join(errors)
        return vm
    fixed = execute([('A',250),('B',251),('A',0),('C',400),('A',1001),('B',1000)])
    assert run('run','formatted.eidra')['data']['value']==fixed['value']
    # Keep a hand-written 0.14 control with explicit cursor advances.
    manual = board.replace('for parcel, row in parcels.manifest()', 'let rows=parcels.manifest(); var row=0; while row<len(rows)').replace('let fee =','let parcel=rows[row]; let fee =').replace('set rejected = rejected + 1;\n        }','set rejected = rejected + 1;\n        } set row=row+1;')
    loop = rates.replace('for band in rates() {','let bands=rates(); var i=0; while i<len(bands) {let band=bands[i]; set i=i+1;')
    def control(expected):
        put('board.eidra',manual)
        put('postage.eidra',loop)
        x=run('run','board.eidra','--project',m,tool=old)['data']
        assert all(x[k]==expected[k] for k in ('output','type','value'))
        put('board.eidra',board)
        put('postage.eidra',rates)
    control(fixed)
    rows=[(z,w) for z in 'ABC' for w in [-1,0,1,249,250,251,999,1000,1001]]
    put('parcels.eidra',parcels[:parcels.index('[')]+'['+','.join(f'record(zone:"{z}",grams:{w})' for z,w in rows)+parcels[parcels.index(']'):])
    matrix=execute(rows)
    control(matrix)
    put('parcels.eidra',parcels)
    put('board.eidra',board.replace('set accepted = accepted + 1;', 'set accepted = accepted + 0;'))
    for engine in ['vm','ref']:
        r=run('run','board.eidra','--project',m,'--engine',engine,rc=1)
        assert r['diagnostic']['code']=='E2101' and r['diagnostic']['obligation'].endswith('#accounted'),r
    print('dispatch OK',fixed['value'],len(rows),matrix['value'],'old EIB identical, 0.14 control, proof_unknown, invariant failed as expected')
