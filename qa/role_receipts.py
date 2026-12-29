"""Compare standalone receipts from the development and 0.18 tools, in that order."""
from pathlib import Path
import os,hashlib,json,subprocess as sp,sys,tempfile
if not __debug__:
 raise SystemExit('Assertions required')
new,old=[Path(a).resolve() for a in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local',prefix='回执 ') as tmp:
 d=Path(tmp)
 for f in Path('examples/invoicing').glob('*.eidra*'):
    (d/f.name).write_bytes(f.read_bytes())
 src=(d/'counter.eidra').read_bytes()
 (d/'single.eidra').write_bytes(b'edition 1;\n'+src[src.index(b'fn packs'):src.index(b'fn line')])
 def cmd(bin,*args,audit=False,rc=0):
    t=bin/(('eidra-audit' if audit else 'eidra')+('.exe' if os.name=='nt' else ''))
    p=sp.run([t,*args,*(() if audit else ('--json',))],cwd=d,capture_output=True,timeout=20)
    assert p.returncode==rc,(args,p.stdout[:400])
    return json.loads(p.stdout)
 for tool,name in [(old,'old'),(new,'new')]:
    v=cmd(tool,'verify','single.eidra','--function','packs','--out',name+'.receipt.json')
    assert v['data']['visited']==501
 assert (d/'old.receipt.json').read_bytes()==(d/'new.receipt.json').read_bytes()
 h=hashlib.sha256((d/'old.receipt.json').read_bytes()).hexdigest()
 for tool in [old,new]:
    assert cmd(tool,'single.eidra','packs','old.receipt.json',audit=True)['receiptSha256']==h
 cmd(new,'link','counter.eidra','--project','bills.eidrap','--out','linked.eidra')
 assert cmd(new,'linked.eidra','packs','old.receipt.json',audit=True,rc=1)['diagnostic']['code']=='E4101'
 print('0.18 and development receipts identical on standalone packs, 501 rows, SHA256',h,'linked receipt rejected E4101')
