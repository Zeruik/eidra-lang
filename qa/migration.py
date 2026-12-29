"""Exercise two trusted, versioned portable installations and read real OS high water marks."""
from pathlib import Path
import ctypes, hashlib, json, os, shutil, subprocess, sys, tempfile

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"tools"))
from switch_version import switch, select as activate

WIN = sys.platform == 'win32'
EXT = '.exe' if WIN else ''
OLD, NEW = '0.20.0-alpha.1', '0.21.0-alpha.1'
def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def peak(proc):
    class Memory(ctypes.Structure):
        _fields_ = [('cb',ctypes.c_uint32),('faults',ctypes.c_uint32),('peak',ctypes.c_size_t),('rest',ctypes.c_size_t*7)]
    mem = Memory()
    mem.cb = ctypes.sizeof(mem)
    if not ctypes.windll.psapi.GetProcessMemoryInfo(ctypes.c_void_p(int(proc._handle)),ctypes.byref(mem),mem.cb):
        raise ctypes.WinError()
    return mem.peak

def measure(command):
    if not WIN:
        command=['/usr/bin/time','-f','%M',*command]
    with subprocess.Popen(command,stdout=subprocess.PIPE,stderr=subprocess.PIPE) as p:
        out,err=p.communicate(timeout=30)
        assert p.returncode==0,(command,err)
        rss=peak(p) if WIN else int(err.strip())*1024
        assert rss>0
        return out,rss

def exercise(root, oldbin, newbin):
    active=root/'active'
    def select(version): activate(root,version)
    def tool(audit=False):
        version=active.read_text(encoding='ascii')
        assert version in (OLD,NEW)
        return root/version/'bin'/(('eidra-audit' if audit else 'eidra')+EXT)
    def run(*args, rc=0, audit=False):
        p=subprocess.run([tool(audit), *args],capture_output=True,timeout=30)
        assert p.returncode==rc,(args,p.stdout,p.stderr)
        return p.stdout.strip()
    for version,src in [(OLD,oldbin),(NEW,newbin)]:
        dest=root/version/'bin'
        dest.mkdir(parents=True)
        for name in ('eidra','eidra-audit'):
            original=src/(name+EXT)
            target=dest/original.name
            shutil.copyfile(original,target)
            if not os.access(target,os.X_OK): target.chmod(0o755)
            assert sha(original)==sha(target)
    select(OLD)
    assert run('version').decode()=='eidra '+OLD
    data=root/'用户 数据'
    data.mkdir()
    src=data/'signal.eidra'
    shutil.copyfile('examples/signal.eidra',src)
    image=data/'old.eib'
    proof=data/'old.receipt.json'
    run('compile',src,'--out',image)
    run('verify',src,'--out',proof)
    # Capture a genuine opcodes 25 and 26 image and compare the new tool's encoding.
    for unit in Path('examples/monitor').glob('*.eidra'):
        shutil.copyfile(unit,data/unit.name)
    stock=data/'linked.eidra'
    fold=data/'fold.eib'
    subprocess.run([tool().resolve(),'link','monitor.eidra','--units','sample,stats,policy','--out',stock.name],
                   cwd=data,check=True,capture_output=True,timeout=30)
    run('compile',stock,'--out',fold)
    groups=json.loads(run('run',fold,'--json'))['data']
    assert groups['value'][0]['sum']==60 and groups['output']=='reject line 3\nreject line 5\nreject line 7\n'
    original={p:sha(p) for p in data.iterdir()}
    expected=run('run',image)
    def upgrade(expected_hash,smoke): return switch(root,NEW,expected_hash,smoke)
    broken=root/'broken.eib'
    broken.write_bytes(image.read_bytes()[:-1])
    valid=sha(newbin/('eidra'+EXT))
    assert upgrade('0'*64,image)=='rejected' and active.read_text()==OLD
    assert upgrade(valid,broken)=='rolled-back' and active.read_text()==OLD
    assert run('run',image)==expected
    assert upgrade(valid,image)=='active'
    assert json.loads(run('run',fold,'--json'))['data']==groups
    rebuilt=root/'rebuilt.eib'
    run('compile',stock,'--out',rebuilt)
    assert sha(rebuilt)==sha(fold)
    assert json.loads(proof.read_bytes())['schema']=='eidra.receipt/1'
    run(src,'normalize',proof,audit=True)
    assert json.loads(run('inspect',image,'--json'))['data']['executed'] is False
    run('compile',src,'--out',image,rc=2)
    assert all(sha(p)==digest for p,digest in original.items())
    # A program that would fail if inspect attempted execution.
    trap=root/'trap.eib'
    run('compile','examples/fail/ceiling.eidra','--out',trap)
    run('inspect',trap)
    run('run',trap,rc=1)
    newer=root/'new.eib'
    receipt=root/'new.receipt.json'
    run('compile',src,'--out',newer)
    run('verify',src,'--out',receipt)
    assert sha(newer)==sha(image) and sha(receipt)==sha(proof)
    outcome=root/'deposit.eidra'
    shutil.copyfile('examples/returns/deposit.eidra',outcome)
    tagged=root/'tagged.receipt.json'
    run('verify',outcome,'--function','deposit.refund','--out',tagged)
    run(outcome,'deposit.refund',tagged,audit=True)
    for unit in ('routing','deposit','queue'):
        shutil.copyfile('examples/returns/'+unit+'.eidra',data/(unit+'.eidra'))
    queue=data/'queueapp.eidra'
    subprocess.run([tool().resolve(),'link','queue.eidra','--units','routing,deposit','--out',queue.name],
                   cwd=data,check=True,capture_output=True,timeout=30)
    queue_image=root/'queue.eib'
    projected=root/'consumer.receipt.json'
    run('compile',queue,'--out',queue_image)
    run('verify',queue,'--function','routing.review','--out',projected)
    run(queue,'routing.review',projected,audit=True)
    for unit in Path('examples/printshop').glob('*.eidra'):
        shutil.copyfile(unit,data/unit.name)
    shop=data/'shop.eidra'
    subprocess.run([tool().resolve(),'link','batch.eidra','--units','tariff,dispatch,invoice','--out',shop.name],
                   cwd=data,check=True,capture_output=True,timeout=30)
    guarded=root/'shop.receipt.json'
    shop_image=root/'shop.eib'
    run('compile',shop,'--out',shop_image)
    run('verify',shop,'--function','invoice.charge','--out',guarded)
    run(shop,'invoice.charge',guarded,audit=True)
    for unit in Path('examples/studio').iterdir():
        shutil.copyfile(unit,data/unit.name)
    studio_image=data/'budget.eib'
    subprocess.run([tool().resolve(),'compile','budget.eidra','--project','studio.eidrap'],cwd=data,check=True,capture_output=True,timeout=30)
    decision=root/'decision.eidra'
    decision.write_text('edition 1;fn main()->Int{return match(okInt(7),.ok(x)->x,.err(e)->1/0);}')
    decision_image=root/'decision.eib'
    run('compile',decision,'--out',decision_image)
    old_hash=sha(oldbin/('eidra'+EXT))
    assert switch(root,OLD,old_hash,decision_image)=='active'
    assert run('version').decode()=='eidra '+OLD
    previous=root/'previous.eib'
    run('compile',decision,'--out',previous)
    assert sha(previous)==sha(decision_image)
    run(outcome,'deposit.refund',tagged,audit=True)
    previous_tagged=root/'prior.receipt.json'
    run('verify',outcome,'--function','deposit.refund','--out',previous_tagged)
    assert sha(previous_tagged)==sha(tagged)
    previous_queue=root/'prior.eib'
    run('compile',queue,'--out',previous_queue)
    assert sha(previous_queue)==sha(queue_image)
    assert json.loads(run('run',queue_image,'--json'))['data']['value']==3
    run(queue,'routing.review',projected,audit=True)
    prior=root/'old-consumer.receipt.json'
    run('verify',queue,'--function','routing.review','--out',prior)
    assert sha(prior)==sha(projected)
    run(shop,'invoice.charge',guarded,audit=True)
    old_guard=root/'old-guard.receipt.json'
    run('verify',shop,'--function','invoice.charge','--out',old_guard)
    assert sha(old_guard)==sha(guarded)
    assert json.loads(run('run',studio_image,'--json'))['data']['value']==5750
    assert json.loads(run('run',shop_image,'--json'))['data']['value']==99
    assert run('run',decision_image)==b'7'

    assert run('run',newer)==expected
    run(src,'normalize',receipt,audit=True)
    assert upgrade(valid,image)=='active'
    run(outcome,'deposit.refund',tagged,audit=True)
    run(queue,"routing.review",projected,audit=True)
    run(outcome,"deposit.refund",previous_tagged,audit=True)
    run(shop,'invoice.charge',guarded,audit=True)
    # Compute actual release asset size totals from the verified binary files.
    sizes=[p.stat().st_size for p in [oldbin/('eidra'+EXT),newbin/('eidra'+EXT),oldbin/('eidra-audit'+EXT),newbin/('eidra-audit'+EXT)]]
    work=root/'inventory.eidra'
    work.write_text('edition 1;\nfn main()->Int {let files='+json.dumps(sizes)+';var i=0;var bytes=0;while i<len(files){set bytes=bytes+files[i];set i=i+1;}return bytes;}\n')
    stats={}
    for label,cmd in [('inventory',[tool(),'run',work]),('inspect',[tool(),'inspect',image]),('audit',[tool(True),src,'normalize',proof])]:
        stats[label]=[]
        for _ in range(3):
            output,rss=measure(cmd)
            if label=='inventory': assert int(output)==sum(sizes)
            stats[label].append(rss)
    print(json.dumps(dict(platform=sys.platform,old=OLD,new=NEW,upgrade='passed',rollback='passed',sizes=sizes,peakBytes=stats,oldImage=sha(image),collectImage=sha(fold),decisionImage=sha(decision_image),outcomeReceipt=sha(tagged),consumerReceipt=sha(projected),guardedReceipt=sha(guarded),studioImage=sha(studio_image),queueImage=sha(queue_image),receipt=sha(proof))))

if __name__=='__main__':
    if not __debug__: raise RuntimeError('Assertions required')
    with tempfile.TemporaryDirectory(dir='.local',prefix='migration-') as td:
        exercise(Path(td).resolve().relative_to(Path.cwd()), *map(Path,sys.argv[1:]))
