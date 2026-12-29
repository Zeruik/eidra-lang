"""Offline multi-entry build acceptance. Use trusted new and 0.11 bin directories."""
import json, os, subprocess, sys, tempfile
from pathlib import Path
if not __debug__: raise SystemExit("Assertions required")
new,old=[Path(x).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as d:
    root=Path(d)
    def run(*args,tool=new,rc=0):
        p=subprocess.run([tool,*args,'--json'],cwd=root,timeout=20,capture_output=True)
        assert p.returncode==rc,(args,p.stdout[:500],p.stderr)
        return json.loads(p.stdout)
    m='studio.eidrap'
    files={p.name:p.read_text(encoding='utf8') for p in Path('examples/studio').iterdir()}
    def put(name,a='',b=''):
        (root/name).write_bytes(files[name].replace(a,b,1).encode())
    for name in files:put(name)
    graph=run('project',m)['data']['affectedEntries']
    assert graph['minutes']==['timesheet','budget'] and graph['rates']==['budget']
    for engine in ['ref','vm']:
        data=run('test',m,'--engine',engine)['data']
        assert [x['entry'] for x in data['entries']]==graph['minutes']
        spent=data['entries'][0]['report']['steps']
        assert run('test',m,'--engine',engine,'--fuel',str(spent),rc=1)['diagnostic']['code']=='E3103'
    first=run('build',m)['data']['entries']
    for item,answer in zip(first,[2+3+5,2*500+3*750+5*500],strict=True):
        image=item['image']
        assert run('run',image,tool=old)['data']['value']==answer
        src=item['entry']+'.eidra'
        assert run('run',src,'--project',m,'--engine','ref')['data']['value']==answer
        run('compile',src,'--project',m)
        assert (root/image).read_bytes()==(root/(item['entry']+'.eib')).read_bytes()
    assert all(x['status']=='unchanged' for x in run('build',m)['data']['entries'])
    put('rates.eidra','750','800')
    updates=run('build',m,'--changed','rates')['data']['entries']
    assert len(updates)==1 and updates[0]['entry']=='budget'
    assert run('run',updates[0]['image'])['data']['value']==5900
    assert run('run',first[1]['image'])['data']['value']==5750
    failed=run('test',m,rc=1)
    assert failed['data']['entry']=='budget' and failed['data']['location']['unit']=='budget'
    assert len(failed['data']['completed'])==1
    put('rates.eidra')
    put('minutes.eidra','+ 14','+ 13')
    assert len(run('build',m,'--changed','minutes')['data']['entries'])==2
    for engine in ['ref','vm']:
        r=run('test',m,'--engine',engine,rc=1)
        assert r['diagnostic']['obligation']=='minutes.blocks#enough'
        assert r['data']['location']['unit']=='minutes'
    put('minutes.eidra','edition 1;','edition 1; import rates;')
    assert 'minutes -> rates -> minutes' in run('project',m,rc=1)['diagnostic']['message']
    put('minutes.eidra')
    put('budget.eidra','fn main','fn missing')
    assert run('build',m,'--changed','timesheet',rc=1)['diagnostic']['code']=='E3102'
    put('budget.eidra')
    put(m,'library rates','entry timesheet')
    assert run('test',m,rc=2)['diagnostic']['code']=='E3100'
    put(m)
    bad=root/first[0]['image']
    bad.write_bytes(b'altered')
    assert run('build',m,rc=2)['diagnostic']['code']=='E3002' and bad.read_bytes()==b'altered'
    assert run('build',m,'--changed','rates')['data']['entries'][0]['status']=='unchanged'
    print('studio OK | 10 blocks, 5750 -> 5900, shared fuel, cycle, duplicate, entry, tamper, recovery')
