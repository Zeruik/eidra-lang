"""Offline authority, API, actual rebuild and receipt checks against a trusted bin."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")
tools = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    for p in Path('examples/parcel').glob('*.eidra*'):
        (root / p.name).write_bytes(p.read_bytes())

    def run(*args, audit=False, rc=0):
        name = 'eidra-audit' if audit else 'eidra'
        exe = tools / (name + ('.exe' if os.name == 'nt' else ''))
        r = subprocess.run([exe,*args,*(() if audit else ('--json',))],
                           cwd=root, capture_output=True, timeout=20)
        assert r.returncode == rc,(args,r.stdout[:900],r.stderr)
        return json.loads(r.stdout)

    m = 'parcels.eidrap'
    old = (root/'cartons.eidra').read_text()
    new = (root/'trial.eidra').read_text()
    def put(name, body):
        (root/(name+'.eidra')).write_bytes(body.encode())
    put('cartons',old)
    def review(body,rc=0,lib='cartons'):
        put('trial',body)
        return run('project',m,'--replace',lib+'=trial',rc=rc)['data']
    def entries(data):
        return data['entries']
    def link(dst):
        run('link','labels.eidra','--project',m,'--out',dst)

    target = 'cartons.boxes'
    receipt = 'boxes.receipt.json'
    link('before.eidra')
    run('verify','before.eidra','--function',target,'--out',receipt)
    run('before.eidra',target,receipt,audit=True)
    for invalid in ('labels=trial','cartons=padding','cartons=../trial','cartons=missing'):
        run('project',m,'--replace',invalid,rc=2)
    assert review(old)['changes']==[]
    assert review(old.replace('items','units'))['changes'][0]['changes']==['parameter-1-name']
    assert review(old.replace('expose spare;',''))['changes'][0]['changes']==['removed']
    changed = review(new)
    assert changed['changes'][0]['changes']==['parameter-1-proof-domain']
    assert [x['evidence'] for x in entries(changed)]==['stale','stale','replay-required']
    assert review(new)==changed and changed['behavior']=='unknown'
    assert not list(root.glob('*.eib'))

    spare = old[old.index('    fn spare'):]
    for decl,reason,code in [
        ('fn boxes(items: Bool) -> Int { return 0; }','parameter-1-type','E1301'),
        ('fn boxes(items: Int) -> Bool { return true; }','return-type','E1301'),
        ('task boxes(items: Int) -> Int { return 1; }','requires-task','E1401'),
        ('fn boxes(items: Int, size: Int) -> Int { return 0; }','arity','E1308')]:
        body = old[:old.index('    fn boxes')] + decl + '\n' + spare
        data = review(body,1)
        assert reason in data['changes'][0]['changes']
        rows = entries(data)
        assert [x['diagnostic']['code'] for x in rows[:2]]==[code,code]
        assert rows[2]['status']=='compiled'
        put('cartons',body)
        assert run('build',m,rc=1)['diagnostic']['code']==code
        assert not list(root.glob('*.eib'))
        put('cartons',old)
    # Record types are structural. Source order is irrelevant, field names matter.
    shape = 'Record(sheets: Int, fragile: Bool)'
    padding = ('edition 1; import cartons; module padding { fn sheets(count: Int) -> '
               +shape+' { return record(sheets: cartons.boxes(count) * 2, fragile: false); } }')
    saved = {k:(root/k).read_bytes() for k in ['padding.eidra','pick.eidra']}
    put('padding',padding)
    put('pick','edition 1; import padding; fn main() -> Int { return padding.sheets(13).sheets; }')
    assert review(padding.replace(shape,'Record(fragile: Bool, sheets: Int)'),lib='padding')['changes']==[]
    rename = review(padding.replace('sheets:','wrap:'),1,'padding')
    assert rename['changes'][0]['changes']==['return-type']
    assert [x['status'] for x in entries(rename)]==['compiled','rejected','compiled']
    for k,v in saved.items():
        (root/k).write_bytes(v)
    cyclic = old.replace('edition 1;', 'edition 1; import padding;')
    assert review(cyclic,1)['unit']=='padding'
    simple = 'edition 1; module padding { fn sheets(count: Int) -> Int { return 2; } }'
    removed = review(simple,lib='padding')
    assert removed['beforeImports']==['cartons'] and removed['afterImports']==[]
    assert [x['evidence'] for x in entries(removed)]==['replay-required','stale','replay-required']
    put('padding',simple)
    assert len(run('build',m)['data']['entries'])==3
    assert run('run','pick.eidra','--project',m)['data']['value']==2

    (root/'padding.eidra').write_bytes(Path('examples/parcel/padding.eidra').read_bytes())
    put('cartons',new)
    link('after.eidra')
    run('after.eidra',target,receipt,audit=True,rc=1)
    run('verify','after.eidra','--function',target,'--out','fresh.receipt.json')
    run('after.eidra',target,'fresh.receipt.json',audit=True)
    built = run('build',m)['data']['entries']
    for item,row,answer in zip(built,entries(changed),[3,6,13],strict=True):
        assert hashlib.sha256((root/item['image']).read_bytes()).hexdigest()==row['artifactSha256']
        assert run('run',item['image'])['data']['value']==answer
        assert run('run',row['entry']+'.eidra','--project',m,'--engine','ref')['data']['value']==answer
    assert all(x['status']=='unchanged' for x in run('build',m)['data']['entries'])
    put('cartons',old)
    bug = old.replace('(items + 5) / 6','items / 6',1)
    assert review(bug)['changes']==[]
    put('cartons',bug)
    link('broken.eidra')
    fail = run('verify','broken.eidra','--function',target,rc=1)
    assert fail['status']=='counterexample',fail
    assert fail['data']['counterexample']['call']=='cartons.boxes(1)'
    for engine in ['ref','vm']:
        run('test',m,'--engine',engine,rc=1)
    print('parcel OK: 3/6/13, caller breakage, dependency, stale receipt, counterexample')
