"""Module aliases in an isolated gallery. Pass new and trusted 0.13 bin directories."""
import json, os, subprocess, sys, tempfile
from pathlib import Path
if not __debug__:
    raise SystemExit('Assertions required')
new,old=[Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,rc=0,audit=False):
        stem='eidra-audit' if audit else 'eidra'
        exe=tool/(stem+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*(() if audit else ('--json',))],cwd=root,capture_output=True,timeout=20)
        assert p.returncode==rc,(args,p.stdout[:650],p.stderr)
        return json.loads(p.stdout)
    units={p.stem:p.read_text() for p in Path('examples/gallery').glob('*.eidra')}
    m='gallery.eidrap'
    (root/m).write_bytes((Path('examples/gallery')/m).read_bytes())
    def put(name,body):
        (root/(name+'.eidra')).write_bytes(body.encode())
    for n,s in units.items():
        put(n,s)
    def link(name):
        run('link','catalog.eidra','--project',m,'--out',name+'.eidra')
    metas={u['name']:u for u in run('project',m)['data']['entries'][0]['units']}
    assert metas['sizes']['types']=={'Size':'Record(height:Int,width:Int)'}
    assert set(metas['mount']['types'])=={'Batch','Item'}
    assert 'artwork.Item' not in metas['mount']['api'][0]
    run('project',m,tool=old,rc=1)
    image=run('build',m)['data']['entries'][0]['image']
    assert run('build',m)['data']['entries'][0]['status']=='unchanged'
    assert run('run',image,tool=old,rc=1)['diagnostic']['code']=='E3200'
    link('source')
    ref=run('run','source.eidra','--engine','ref')['data']
    vm=run('run',image)['data']
    assert ref.pop('engine')=='ref' and vm.pop('engine')=='vm' and ref==vm
    def frame(title,w,h):
        return dict(art=dict(paper=dict(width=w,height=h),title=title),
                    outer=dict(width=w+30,height=h+30),rail=2*(w+h)+120)
    assert vm['value']==[frame('Dawn',210,297),frame('Delta',300,200)]
    for engine in ['vm','ref']:
        run('test',m,'--engine',engine)
    run('fmt','source.eidra','--out','formatted.eidra')
    run('fmt','formatted.eidra','--check')
    assert run('run','formatted.eidra')['data']['value']==vm['value']
    target='mount.edge'
    run('verify','source.eidra','--function',target,'--out','edge.receipt.json')
    assert run('source.eidra',target,'edge.receipt.json',audit=True)['admissible']==3000
    assert run('verify','source.eidra','--function','mount.frame',rc=3)['status']=='proof_unknown'
    def invalid(unit,a,b,code):
        put(unit,units[unit].replace(a,b,1))
        r=run('project',m,rc=1)
        assert r['diagnostic']['code']==code and r['data']['unit']==unit,r
        put(unit,units[unit])
    invalid('catalog','mount.Item','Item','E1215')
    invalid('catalog','mount.Item','mount.Margin','E1212')
    invalid('catalog','mount.Item','mount.Unknown','E1211')
    invalid('catalog','let first:', 'let dim: sizes.Size = rows[0].outer; let first:', 'E1602')
    invalid('sizes','type Millimetres = Int;', 'type Millimetres = Int; type Millimetres = Text;','E1210')
    invalid('sizes','type Millimetres = Int;', 'type Millimetres = Int; type A = B; type B = Record(x:A);','E1213')
    invalid('mount','type Margin = Int;', 'type Margin = Int; type More = Record(x:Item);','E1322')
    # A private rename changes linked source and expires the receipt without changing the API.
    renamed=units['sizes'].replace('Millimetres','Distance')
    put('trial',renamed)
    data=run('project',m,'--replace','sizes=trial')['data']
    assert data['entries'][0]['evidence']=='stale' and 'changedTypes' not in data
    put('sizes',renamed)
    link('renamed')
    assert run('run','renamed.eidra')['data']==dict(vm,engine='vm')
    run('renamed.eidra',target,'edge.receipt.json',audit=True,rc=1)
    put('sizes',units['sizes'])
    put('trial',units['sizes'].replace('export type Size','type Size'))
    data=run('project',m,'--replace','sizes=trial',rc=1)['data']
    assert data['changedTypes']==['Size'] and not data['accepted']
    # A semantic bug keeps the types intact.
    put('mount',units['mount'].replace('outer.width + outer.height','outer.width + outer.width'))
    for engine in ['vm','ref']:
        d=run('test',m,'--engine',engine,rc=1)['diagnostic']
        assert d['obligation']=='mount.frame#perimeter',d
    print('gallery OK | rails 1134/1120 | 3000 audited | stale receipt, visibility, perimeter')
