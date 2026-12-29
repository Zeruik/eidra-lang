"""Exercise two coupled source replacements in temporary copies with trusted binaries."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")
new, old = (Path(x).resolve() for x in sys.argv[1:])
with tempfile.TemporaryDirectory(dir='.local') as d:
    root = Path(d)
    for p in Path('examples/loom').glob('*.eidra*'):
        (root/p.name).write_bytes(p.read_bytes())
    def run(*args, tool=new, audit=False, rc=0):
        exe = ('eidra-audit' if audit else 'eidra') + ('.exe' if os.name=='nt' else '')
        p = subprocess.run([tool/exe,*args,*(() if audit else ('--json',))],
                           cwd=root,capture_output=True,timeout=15)
        assert p.returncode==rc,(args,p.stdout[:900],p.stderr)
        return json.loads(p.stdout)
    m = 'loom.eidrap'
    a,b = 'cloth=nextcloth','bundles=nextbundles'
    both = a+','+b
    def files():
        return {p.name:p.read_bytes() for p in root.iterdir()}
    def preview(plan=both,rc=0):
        snapshot=files()
        result=run('project',m,'--replace',plan,rc=rc)
        assert snapshot==files()
        return result
    def snapshot(name,tool):
        run('link','dispatch.eidra','--project',m,'--out',name+'.eidra',tool=tool)
        run('verify',name+'.eidra','--function','cloth.count','--out',name+'.receipt.json',tool=tool)
        run(name+'.eidra','cloth.count',name+'.receipt.json',audit=True)
    snapshot('prior',old)
    prior=run('build',m,tool=old)['data']['entries']
    assert run('run',prior[0]['image'])['data']['value']==2
    for plan,code,file in [(a,'E1301','bundles.eidra'),(b,'E1314','nextbundles.eidra')]:
        result=preview(plan,1)
        assert result['diagnostic']['code']==code
        data=result['data']
        assert not data['accepted'] and data['file']==file
        assert [r['status'] for r in data['entries']]==['rejected','compiled']
    for bad in [a+','+a,a+',bundles=nextcloth',a+',bundles=cloth',a+',dispatch=nextbundles',a+',bundles=../outside',a+',']:
        preview(bad,2)
    candidate=root/'nextcloth.eidra'
    original=candidate.read_bytes()
    for text,code,reason in [('import bundles;','E1600','cycle'),('import trim;','E1600','duplicate'),('import absent;','E1601','missing')]:
        candidate.write_bytes(original.replace(b'edition 1;',b'edition 1; '+text.encode()))
        result=preview(both,1)
        assert result['diagnostic']['code']==code and reason in result['diagnostic']['message']
        assert result['data']['file']=='nextcloth.eidra'
    candidate.write_bytes(original.replace(b'    ensures maximal:',b'    // ensures maximal:'))
    assert preview()['data']['libraries'][0]['contractEdits']==[]
    candidate.write_bytes(original)
    data=preview()['data']
    assert preview(b+','+a)['data']==data and data['accepted'] and data['behavior']=='unknown'
    assert data['proof']=='not-run' and data['libraries'][0]['contractEdits']==['cloth.count ensures']
    affected,same=data['entries']
    assert affected['beforeGraph']['bundles']==['cloth','trim']
    assert affected['afterGraph']==dict(dispatch=['bundles'],bundles=['cloth'],cloth=['trim'],trim=[])
    assert affected['evidence']=='stale' and same['before']==same['after']
    assert same['evidence']=='replay-required'
    # Apply only in this disposable directory. An old image remains runnable.
    for unit in ['cloth','bundles']:
        (root/(unit+'.eidra')).write_bytes((root/('next'+unit+'.eidra')).read_bytes())
    snapshot('fresh',new)
    run('fresh.eidra','cloth.count','prior.receipt.json',audit=True,rc=1)
    run('prior.eidra','cloth.count','prior.receipt.json',audit=True)
    built=run('build',m)['data']['entries']
    for row,image,answer in zip(data['entries'],built,[2,100],strict=True):
        assert hashlib.sha256((root/image['image']).read_bytes()).hexdigest()==row['artifactSha256']
        for tool in (new,old):
            assert run('run',image['image'],tool=tool)['data']['value']==answer
    for engine in ('ref','vm'):
        run('test',m,'--engine',engine)
    assert all(row['status']=='unchanged' for row in run('build',m)['data']['entries'])
    # Accidental double trim still type checks. The finite count contract survives.
    p=root/'bundles.eidra'
    p.write_bytes(p.read_bytes().replace(b'cut(length)',b'cut(length - 10)'))
    snapshot('doublelinked',new)
    for engine in ('ref','vm'):
        run('test',m,'--engine',engine,rc=1)
    assert run('run','dispatch.eidra','--project',m)['data']['value']==1
    print('loom OK | E1301 E1314 | overlay 2/100 | replay | double trim 1 despite verified count')
