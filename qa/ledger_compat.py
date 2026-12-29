"""Compare trusted 0.19 and development bin folders, each with its own build root."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
old,new=[Path(arg).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for arg in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as temp:
    def call(tool,wd,*args,rc=0):
        p=subprocess.run([tool,*args,'--json'],cwd=wd,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:480])
        return json.loads(p.stdout)
    def build(tool,name,example):
        wd=Path(temp)/name
        wd.mkdir()
        for src in (Path('examples')/example).glob('*.eidra*'):
            (wd/src.name).write_bytes(src.read_bytes())
        r=call(tool,wd,'build',example+'.eidrap')
        image=r['data']['entries'][0]['image']
        return wd,image,r['version']
    a,x,v=build(old,'prior','supply')
    b,y,w=build(new,'current','supply')
    assert v=='0.19.0-alpha.1' and w!=v
    assert (a/x).read_bytes()==(b/y).read_bytes()
    assert call(old,a,'run',x)['data']==call(new,a,'run',x)['data']
    print(v,w,'supply',hashlib.sha256((a/x).read_bytes()).hexdigest())
    c,z,_=build(new,'fresh','ledger')
    d,u,_=build(new,'repeat','ledger')
    assert (c/z).read_bytes()==(d/u).read_bytes()
    assert call(old,c,'check','desk.eidra','--project','ledger.eidrap',rc=1)['diagnostic']['code']=='E1313'
    rejected=call(old,c,'run',z,rc=1)
    assert rejected['diagnostic']['code']=='E3200'
    print('ledger',hashlib.sha256((c/z).read_bytes()).hexdigest(),'old loader',rejected['diagnostic']['code'])
