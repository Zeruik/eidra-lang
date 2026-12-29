"""Compare deterministic charges for equivalent programs. These are not timings."""
import json,os,subprocess,sys,tempfile
from pathlib import Path

if not __debug__: raise SystemExit('Assertions required')
old,new=[Path(arg).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for arg in sys.argv[1:]]
skeleton="""edition 1;
module bin {
 type Count=distinct Int;
 type Sample=TYPE;
 fn check(i:Int,n:Int)->Result<Sample> {
   if n<0 {fail "bad";}
   succeed MAKE;
 }
 fn tally(input:List<Int>)->IntResult {
   try xs=gather(->check,input);
   var sum=0;
   for x in xs {set sum=sum+READ;}
   succeed sum;
 }
}
fn main()->IntResult{return bin.tally([INPUT]);}
"""
forms={
    'plain':('Int','n','x'),
    'direct':('Count','wrap(->Count,n)','unwrap(->Count,x)'),
    'boxed':('Record(n:Count)','record(n:wrap(->Count,n))','unwrap(->Count,x.n)')}
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    wd=Path(tmp)
    for size,bad in [(1,False),(256,False),(4096,False),(4096,True)]:
        nums=[i%13 for i in range(size)]
        if bad:nums[0]=-1
        def case(name,exe):
            typ,make,read=forms[name]
            name+=str(size)+str(int(bad))+("old" if exe==old else "new")
            s=skeleton.replace('TYPE',typ).replace('MAKE',make).replace('READ',read).replace('INPUT',','.join(map(str,nums)))
            (wd/'input.eidra').write_bytes(s.encode())
            def run(*args):
                p=subprocess.run([exe,*args,'--json'],cwd=wd,capture_output=True,timeout=30)
                assert p.returncode==0,p.stdout[:500]
                return json.loads(p.stdout)['data']
            run('compile','input.eidra','--out',name+'.eib')
            vm=run('run',name+'.eib')
            ref=run('run','input.eidra','--engine','ref')
            assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
            assert vm['value']==({'error':'bad'} if bad else {'ok':sum(nums)}),vm
            return (vm['steps'],vm['allocationCharge'],(wd/(name+'.eib')).stat().st_size)
        results={name:case(name,new) for name in forms}
        assert results['boxed']==case('boxed',old)
        print(size,'first failure' if bad else 'success',results,flush=True)
