"""Run from the extracted root with new and previous bin directories."""
from pathlib import Path
import json,subprocess as sp,shutil,tempfile,hashlib,os,sys
if not __debug__: raise SystemExit('Assertions required')
new,old=[Path(p).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for p in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local',prefix='补货 📦 ') as tmp:
 d=Path(tmp)
 def cli(*args,rc=0,exe=new):
    p=sp.run([exe,*args,'--json'],cwd=d,capture_output=True,timeout=20)
    assert p.returncode==rc,(args,p.stdout[:720])
    return json.loads(p.stdout)
 for f in Path('examples/loans').glob('*.eidra*'):
    shutil.copyfile(f,d/f.name)
 prev=cli('build','library.eidrap',exe=old)['data']['entries'][0]['image']
 assert cli('run',prev)['data']==cli('run',prev,exe=old)['data']
 for path in Path('examples/supply').glob('*.eidra*'):
    shutil.copyfile(path,d/path.name)
    for other in ['balance','invoicing']:
        original=Path('examples',other,path.name)
        if original.exists():assert path.read_bytes()==original.read_bytes()
 m='supply.eidrap'
 f=d/'supply.eidra'
 source=f.read_text(encoding='utf8')
 for eng in ['ref','vm']:
    cli('test',m,'--engine',eng)
 cli('link',f.name,'--project',m,'--out','linked.eidra')
 assert cli('verify','linked.eidra','--function','purchase',rc=3)['status']=='proof_unknown'
 # Deliver 3 at 40 less 20. Empty order rejects 1. 13 costs 520 before bad coupon. Paid in full.
 image=cli('build',m)['data']['entries'][0]['image']
 vm=cli('run',image)['data']
 ref=cli('run',f.name,'--project',m,'--engine','ref')['data']
 assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
 assert vm['value']==['100','excess_credit','price_limit','0'],vm
 before=(d/image).read_bytes()
 f.write_bytes(source.replace('stock = counted','stock = amounts.voucher(1)').encode())
 failed=cli('build',m,rc=1)
 e=failed['diagnostic']
 assert e['code']=='E1301' and 'amounts.Credit' in e['message'] and 'quantities.OnHand' in e['message'],e
 assert (d/image).read_bytes()==before
 assert cli('run',image)['data']['value']==vm['value']
 f.write_bytes(source.encode())
 assert (d/cli('build',m)['data']['entries'][0]['image']).read_bytes()==before
 f.write_bytes(source.replace('shelf(stock)','shelf(held)').replace('hold(held)','hold(stock)').encode())
 for eng in ['ref','vm']:
    error=cli('test',m,'--engine',eng,rc=1)['diagnostic']
    assert error['obligation']=='replenishment#payment',error
 print('Five units, payment and replenishment:',vm['value'],e['message'],'old image intact after failed rebuild and repair',hashlib.sha256(before).hexdigest())
