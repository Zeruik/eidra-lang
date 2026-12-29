"""Use trusted current and dev.2 bin directories. All edits stay in a temporary sibling workspace."""
import hashlib,json,os,subprocess,sys,tempfile
from pathlib import Path
if not __debug__: raise RuntimeError('Assertions required')
new,prior=[None if x=='--current-only' else Path(x).resolve()/('eidra.exe' if os.name=='nt' else 'eidra') for x in sys.argv[1:]]
if new is None: raise SystemExit('Current bin directory required')
if prior is None: print('Explicit current-only run. Skipping intermediate dev compatibility.')
m='stock.eidrap'
with tempfile.TemporaryDirectory(dir='.local',prefix='盘点 ') as td:
    root=Path(td)
    def cli(*args,rc=0,exe=new):
        p=subprocess.run([exe,*args,'--json'],cwd=root,capture_output=True,timeout=30)
        assert p.returncode==rc,(args,p.returncode,p.stdout[:420],p.stderr[:200])
        return json.loads(p.stdout)
    def rows(cmd,*args,exe=new):
        return cli(cmd,m,*args,exe=exe)['data']['entries']
    def write(name,s):
        (root/(name+'.eidra')).write_bytes(s.encode())
    def image(row):
        return (root/row['image']).read_bytes()
    def run(row,exe=new):
        return cli('run',row['image'],exe=exe)['data']
    def check(row,expected):
        vm=run(row)
        args=(row['entry']+'.eidra','--project',m,'--engine','ref')
        ref=cli('run',*args)['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref'
        assert vm==ref and vm['value']==expected,(vm,ref)
        for a in [args,(row['image'],)]:
            assert cli('run',*a,'--fuel',str(vm['steps']-1),rc=1)['diagnostic']['code']=='E2001'
            assert cli('run',*a,'--fuel',str(vm['steps']))['data']['value']==expected
        return vm
    src={}
    for f in Path('examples/stock').glob('*.eidra*'):
        src[f.stem]=f.read_text(encoding='utf8')
        (root/f.name).write_bytes(f.read_bytes())
    stock=['booked','damage','shelf']
    expected=[16-5-2,16]
    if prior is not None: old=rows('build',exe=prior)
    project=rows('project')
    base=rows('build')
    saved=list(map(image,base))
    budget=[]
    for i,roles in enumerate([stock,['shelf']]):
        instances=[dict(function='readings.'+f,role=r+'.Count') for f in ('choose','current') for r in roles]
        assert project[i]['roleInstances']==instances==base[i]['report']['roleInstances']
        if prior is not None: assert image(old[i])==saved[i] and run(old[i])==run(old[i],prior)
        budget.append(check(base[i],expected[i]))
    print('images',[hashlib.sha256(x).hexdigest() for x in saved],'budget',[(v['steps'],v['allocationCharge']) for v in budget],flush=True)
    for eng in ('ref','vm'): cli('test',m,'--engine',eng)
    assert all(r['status']=='unchanged' for r in rows('build'))
    side=root/(base[0]['image']+'.build.json')
    original=side.read_bytes()
    side.write_bytes(original.replace(b'booked.Count',b'damage.Count'))
    assert side.read_bytes()!=original
    def quarantine():
        path=root/base[0]['image']
        before=path.read_bytes(),side.read_bytes()
        assert cli('build',m,'--changed','booked',rc=2)['diagnostic']['code']=='E3002'
        assert before==(path.read_bytes(),side.read_bytes())
        for p in (path,side):
            p.rename(root/(p.name+'.saved'+str(len(list(root.glob('*.saved*'))))))
    quarantine()
    assert rows('build','--changed','booked')[0]['status']=='compiled'
    assert side.read_bytes()==original
    (root/base[0]['image']).write_bytes(saved[1])
    quarantine()
    assert rows('build')[0]['status']=='compiled' and image(base[0])==saved[0]
    lib=src['readings']
    bad=lib.replace('expose current;', '')
    # Hide current explicitly by exposing only the private helper.
    write('trial',bad.replace('module readings','expose choose;\nmodule readings'))
    rejected=cli('project',m,'--replace','readings=trial',rc=1)['data']['entries']
    assert all(r['status']=='rejected' and 'afterRoleInstances' not in r for r in rejected)
    # Replace last by first without changing types or the instance set.
    alt=lib.replace('len(values) - 1','0')
    write('trial',alt)
    preview=rows('project','--replace','readings=trial')
    assert all(r['evidence']=='stale' and r['beforeRoleInstances']==r['afterRoleInstances'] for r in preview)
    assert (root/'readings.eidra').read_text()==lib
    write('readings',alt)
    changed=rows('build','--changed','readings')
    assert [r['report']['artifactSha256'] for r in changed]==[r['artifactSha256'] for r in preview]
    assert [run(r)['value'] for r in changed]==[20,20]
    assert [run(r)['value'] for r in base]==expected
    for eng in ('ref','vm'): cli('test',m,'--engine',eng,rc=1)
    write('readings',lib)
    broken=src['balance'].replace('booked.checked(reserved)','damage.checked(reserved)')
    write('balance',broken)
    fail=cli('build',m,'--changed','shelf',rc=1)
    span=fail['diagnostic']['span']
    assert fail['data']['unit']=='balance' and fail['diagnostic']['code']=='E1301'
    assert broken[span['start']:span['end']]=='damage.checked(reserved)'
    assert list(map(image,base))==saved and side.read_bytes()==original
    write('balance',src['balance'])
    assert all(r['status']=='unchanged' for r in rows('build'))
    # Replace one caller, retaining its explicit import. The instance set shrinks.
    reduced=src['balance'].replace('booked.', 'shelf.')
    write('trial',reduced)
    plan=rows('project','--replace','balance=trial')
    assert [len(r['afterRoleInstances']) for r in plan]==[4,2]
    assert [r['evidence'] for r in plan]==['stale','replay-required']
    write('balance',reduced)
    single=rows('build','--changed','balance')
    assert len(single)==1 and single[0]['report']['roleInstances']==plan[0]['afterRoleInstances']
    assert image(single[0])==image(rows('build')[0])
    # Same nominal substitution on two sides can silently reclassify the error.
    for eng in ('ref','vm'):
        assert cli('test',m,'--engine',eng,rc=1)['diagnostic']['obligation']=='shipping#order'
    write('balance',src['balance'])
    # Removing an import changes the reverse graph. Do not assume deleted
    # edges are covered by selecting the former provider alone.
    write('census','edition 1;\nimport shelf;\nfn main()->Int{return shelf.units(shelf.count(14));}\n')
    assert [r['entry'] for r in rows('build','--changed','readings')]==['dispatch']
    newcensus=rows('build','--changed','census')[0]
    assert 'roleInstances' not in newcensus['report']
    assert run(newcensus)['value']==14 and run(base[1])['value']==16
    assert image(rows('build')[1])==image(newcensus)
    write('census',src['census'])
    cli('link','dispatch.eidra','--project',m,'--out','full.eidra')
    for f in ('readings.current','readings.choose','balance.free'):
        assert cli('verify','full.eidra','--function',f,rc=3)['status']=='proof_unknown'
    # Generate three concrete pairs as an independent lowering control.
    body=lib.split('module readings {')[1].rsplit('}',1)[0]
    concrete='edition 1;\n'+''.join('import '+r+';\n' for r in stock)
    concrete+=''.join('expose current'+r+';\n' for r in stock)+'module readings {'
    for role in stock:
        concrete+=body.replace('<T: role>','').replace('T',role+'.Count').replace('choose','choose'+role).replace('current','current'+role)
    write('readings',concrete+'}\n')
    for name in ['balance','census']:
        s=src[name]
        for role in stock:s=s.replace('current('+role,'current'+role+'('+role)
        write(name,s)
    for i,row in enumerate(rows('build')):
        assert 'roleInstances' not in row['report'] and check(row,expected[i])==budget[i]
    for eng in ('ref','vm'): cli('test',m,'--engine',eng)
    print('stock: dev.2 replay, corrupt pair refusal and recovery, API rejection, stale private helper, reclassification, concrete control OK')
