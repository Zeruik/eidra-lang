"""Two-root integration. Pass development and previous trusted bin folders."""
import json, subprocess, tempfile, sys, os
from pathlib import Path
if not __debug__: raise SystemExit('Assertions required')
exe='eidra.exe' if os.name=='nt' else 'eidra'
new,old=[Path(d).resolve()/exe for d in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as directory:
    root=Path(directory)
    inputs={f.name:f.read_text(encoding='utf8') for f in Path('examples/catering').iterdir()}
    def put(file,edit=None):
        s=inputs[file]
        if edit:
            assert edit[0] in s
            s=s.replace(*edit,1)
        (root/file).write_bytes(s.encode())
    for name in inputs: put(name)
    def cli(*args,rc=0,tool=new):
        p=subprocess.run([tool,*args,'--json'],cwd=root,capture_output=True,timeout=15)
        assert p.returncode==rc,(args,p.stdout[:700],p.stderr)
        return json.loads(p.stdout)
    manifest='shop.eidrap'
    flags=['--project',manifest]
    def report():
        r=cli('project',manifest)
        assert r['trust']=='static'
        return {x['entry']:x for x in r['data']['entries']}
    entries=report()
    assert set(entries)=={'quote','packing'}
    assert entries['quote']['units'][0]['api']==['fn trays.count(guests: Int in 0..60) -> Int']
    assert entries['quote']['units'][0]['sha256']==entries['packing']['units'][0]['sha256']
    for name,expected in [('quote',4*1800+3*2400),('packing',sum((n+5)//6 for n in [0,1,6,7,13,19]))]:
        src=name+'.eidra'
        bundle=name+'bundle.eidra'
        cli('link',src,*flags,'--out',bundle)
        cli('compile',src,*flags)
        cli('compile',bundle,tool=old)
        assert (root/(name+'.eib')).read_bytes()==(root/(name+'bundle.eib')).read_bytes()
        for f,engine,opts,tool in [(src,'ref',flags,new),(src,'vm',flags,new),(name+'.eib','vm',[],old)]:
            r=cli('run',f,*opts,'--engine',engine,tool=tool)
            assert r['data']['value']==expected and r['sourceSha256']==entries[name]['sourceSha256']
            cli('test',f,*opts,'--engine',engine,tool=tool)
        print(name,expected,'source, VM and previous EIB reader agree')
    assert cli('verify','packingbundle.eidra','--function','trays.count',rc=3)['status']=='proof_unknown'
    put('menu.eidra',('2400','2450'))
    edited=report()
    assert edited['quote']!=entries['quote'] and edited['packing']==entries['packing']
    cli('compile','packing.eidra',*flags,'--out','same.eib')
    assert (root/'same.eib').read_bytes()==(root/'packing.eib').read_bytes()
    put('menu.eidra')
    put('trays.eidra',('n + 5','n + 4'))
    changed=report()
    assert all(entries[a]['sourceSha256']!=changed[a]['sourceSha256'] for a in entries)
    cli('compile','packing.eidra',*flags,'--out','broken.eib')
    for f,engine,opts in [('packing.eidra','ref',flags),('broken.eib','vm',[])]:
        d=cli('run',f,*opts,'--engine',engine,rc=1)['diagnostic']
        assert d['obligation']=='trays.count#minimal'
        print(engine,d['code'],d['obligation'])
    for engine in ['ref','vm']:
        result=cli('run','packing.eidra',*flags,'--engine',engine,rc=1)
        assert result['data']['unit']=='trays'
        assert result['diagnostic']['start']['line']==6
    put('trays.eidra')
    for file,edit,code in [
        ('packing.eidra',('trays.count','trays.roundUp'),'E1603'),
        ('quote.eidra',('let lunch','let bad = collect(-> menu.price, [false]); let lunch'),'E1603'),
        ('trays.eidra',('expose count','expose missing'),'E1600'),
        ('trays.eidra',('expose count','expose count; expose count'),'E1600'),
        ('menu.eidra',('import trays;','import quote;'),'E1600'),
        ('menu.eidra',('import trays;','import packing;'),'E1601'),
        ('quote.eidra',('menu.order(19','menu.order(false'),'E1301')]:
        put(file,edit)
        r=cli('compile','packing.eidra',*flags,'--out','blocked.eib',rc=1)
        assert r['diagnostic']['code']==code,(edit,r)
        assert not (root/'blocked.eib').exists()
        put(file)
    for bad in ['library ../menu','library menu.eidra','entry quote','library menu extra']:
        put(manifest,('library menu',bad))
        cli('project',manifest,rc=2)
    put(manifest)
    assert report()==entries
    print('API isolation, callback, type, path, invalidation and recovery OK')
