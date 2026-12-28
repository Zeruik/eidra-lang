"""Installed link/1 acceptance. Uses only the synthetic restock fixture."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")
bin_dir = Path(sys.argv[1]).resolve()
suffix = '.exe' if os.name == 'nt' else ''
fixtures = {p.name: p.read_bytes().replace(b'\r\n', b'\n')
            for p in Path('examples/restock').glob('*.eidra')}
with tempfile.TemporaryDirectory(dir='.local') as temp:
    root = Path(temp)
    def invoke(*args, rc=0, audit=False):
        tool = bin_dir / (('eidra-audit' if audit else 'eidra') + suffix)
        p = subprocess.run([tool, *args, *([] if audit else ['--json'])],
                           cwd=root, capture_output=True, timeout=20)
        assert p.returncode == rc, (args, p.stdout, p.stderr)
        return json.loads(p.stdout)
    def link(stem, units='stock,packing', rc=0):
        return invoke('link', 'plan.eidra', '--units', units,
                      '--out', stem+'.eidra', rc=rc)
    def set_file(key, before, after):
        file = key+'.eidra'
        assert before in fixtures[file]
        (root/file).write_bytes(fixtures[file].replace(before, after))
    for name, data in fixtures.items():
        (root/name).write_bytes(data)
    assert invoke('check','plan.eidra',rc=1)['diagnostic']['code']=='E1603'
    a = link('one')
    assert a == link('two', 'packing,stock')
    assert [u['name'] for u in a['data']['units']] == ['packing','stock','plan']
    link('one', rc=2)
    for n in ['one','two']:
        invoke('compile', n+'.eidra')
    for ext in ['.eidra','.eib','.eib.build.json']:
        assert (root/('one'+ext)).read_bytes() == (root/('two'+ext)).read_bytes()
    for args in [('one.eidra','--engine','ref'),('one.eib',)]:
        r = invoke('run', *args)['data']
        assert r['value'] == 4 and r['output'].splitlines() == [
            'SKU 1 cartons 3','SKU 2 cartons 0','SKU 3 cartons 0','SKU 4 cartons 1']
        invoke('test', *args)
    fn = 'packing.cartons'
    cert = 'box.receipt.json'
    invoke('verify','one.eidra','--function',fn,'--out',cert)
    assert invoke('one.eidra',fn,cert,audit=True)['admissible'] == 121
    assert invoke('verify','one.eidra','--function','stock.order',rc=3)['status']=='proof_unknown'
    set_file('packing',b'edition 1;',b'edition 1; // changed')
    assert link('changed')['sourceSha256'] != a['sourceSha256']
    assert invoke('changed.eidra',fn,cert,audit=True,rc=1)['diagnostic']['code']=='E4101'
    set_file('packing',b'units + 11',b'units + 10')
    link('broken')
    invoke('compile','broken.eidra')
    assert invoke('verify','broken.eidra','--function',fn,rc=1)['data']['counterexample']['call']=='packing.cartons(1)'
    for args in [('broken.eidra','--engine','ref'),('broken.eib',)]:
        assert invoke('test',*args,rc=1)['diagnostic']['obligation']=='packing.cartons#enough'
    for key,before,after,code in [
        ('packing',b'edition 1;',b'edition 1; import stock;', 'E1600'),
        ('packing',b'module packing',b'module other','E1600'),
        ('packing',b'fn cartons',b'task cartons','E1401'),
        ('packing',b'edition 1;',b'edition 2;','E1600'),
        ('stock',b'import packing;',b'import packing; import packing;', 'E1600'),
        ('stock',b'import packing;',b'import "../packing";','E1600'),
        ('stock',b'cartons(shortage)',b'cartons(true)','E1301'),
        ('plan',b'return total;',b'return packing.cartons(total);','E1602')]:
        set_file(key,before,after)
        r=link('reject',rc=1)
        assert r['diagnostic']['code']==code and r['data']['unit']==('stock' if code=='E1401' else key),r
        (root/(key+'.eidra')).write_bytes(fixtures[key+'.eidra'])
    assert link('reject','stock',1)['diagnostic']['code']=='E1601'
    for names in ['stock,../packing','stock,stock','stock,Packing','stock,/packing','stock,packed.exe']:
        link('reject',names,2)
    assert not (root/'reject.eidra').exists()
    if os.name=='posix':
        (root/'alias.eidra').symlink_to('packing.eidra')
        link('reject','stock,alias',2)
    print('link/1 OK',a['sourceSha256'])

# Only an exact open sibling can satisfy an import. Closing it must clear edges.
sys.path.insert(0, str(Path(__file__).resolve().parent))
from protocols import call, request
def doc(folder, key):
    return {'uri': 'file:///'+folder+'/'+key+'.eidra'}
def opened(folder, key):
    item = dict(doc(folder,key), version=1, text=fixtures[key+'.eidra'].decode())
    return request('textDocument/didOpen', {'textDocument':item})
at = dict(textDocument=doc('project','stock'),position={'line':12,'character':25})
msgs = [request('initialize',{},1),request('initialized'),
        opened('other','packing'),opened('project','stock'),
        request('textDocument/definition',at,2),opened('project','packing'),
        request('textDocument/definition',at,3),
        request('textDocument/didClose',{'textDocument':doc('project','packing')}),
        request('textDocument/definition',at,4),request('shutdown',{},5),request('exit')]
items=call(bin_dir/('eidra'+suffix),'lsp',msgs)
direct={r['id']:r['result'] for r in items if 'id' in r}
assert direct[2] is None and direct[4] is None
assert direct[3]['uri']==doc('project','packing')['uri']
updates=[r['params']['diagnostics'] for r in items if r.get('params',{}).get('uri')==at['textDocument']['uri']]
assert [ds[0]['code'] if ds else None for ds in updates]==['E1601',None,'E1601']
print('LSP sibling isolation and close OK')
