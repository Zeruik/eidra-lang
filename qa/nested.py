"""Offline timetable acceptance. Pass the new bin and trusted 0.13 bin."""
from pathlib import Path
import json, os, subprocess, sys, tempfile
if not __debug__:
    raise SystemExit('Assertions required')
new,old=[Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,rc=0,audit=False):
        stem='eidra-audit' if audit else 'eidra'
        exe=tool/(stem+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*(() if audit else ('--json',))],cwd=root,capture_output=True,timeout=20)
        assert p.returncode==rc,(args,p.stdout[:550],p.stderr)
        return json.loads(p.stdout)
    def copy(name):
        for p in Path('examples',name).glob('*.eidra*'):
            (root/p.name).write_bytes(p.read_bytes())
    copy('timetable')
    m='schedule.eidrap'
    assert run('project',m,tool=old,rc=1)['diagnostic']['code']=='E1313'
    run('project',m)
    for engine in ['ref','vm']:
        run('test',m,'--engine',engine)
    im=run('build',m)['data']['entries'][0]['image']
    assert run('build',m)['data']['entries'][0]['status']=='unchanged'
    assert run('run',im,tool=old,rc=1)['diagnostic']['code']=='E3200'
    ref=run('run','board.eidra','--project',m,'--engine','ref')['data']
    vm=run('run',im)['data']
    assert ref.pop('engine')=='ref' and vm.pop('engine')=='vm' and ref==vm
    def stop(name,x):
        return dict(name=name,time={'ok':x} if isinstance(x,int) else {'error':x})
    def trip(a,x,b,y,error=None):
        duration={'error':error} if error else {'ok':(y-x)%1440}
        return dict(stops=dict(depart=stop(a,x),arrive=stop(b,y)),duration=duration)
    assert ref['value']==[trip('Hill',1435,'Lake',12),trip('Lake',480,'Park',510),
        trip('Park',510,'Quay','range','arrival_range'),trip('Quay','empty','Hill','syntax','departure_empty')]
    run('link','board.eidra','--project',m,'--out','journey.eidra')
    name='clock.remaining'
    run('verify','journey.eidra','--function',name,'--out','day.receipt.json')
    audit=run('journey.eidra',name,'day.receipt.json',audit=True)
    assert audit['domainSize']==audit['admissible']==1440
    assert run('verify','journey.eidra','--function','route.trip',rc=3)['status']=='proof_unknown'
    route=root/'route.eidra'
    data=route.read_bytes()
    route.write_bytes(data.replace(b'depart: clock.stop(origin',b'depart: clock.stop(destination'))
    for engine in ['ref','vm']:
        fail=run('test',m,'--engine',engine,rc=1)['diagnostic']
        assert fail['code']=='E2101' and fail['obligation']=='route.trip#ordered',fail
    route.write_bytes(data)
    # Independent modular arithmetic over a cross product spanning midnight.
    pairs=[(a,b) for a in (0,1,60,720,1439) for b in (0,1,59,720,1439)]
    calls=','.join(f'route.trip("A","{a}","B","{b}")' for a,b in pairs)
    board=root/'board.eidra'
    board.write_text(board.read_text().split('    return [')[0]+'    return ['+calls+'];\n}\n')
    for engine in ['ref','vm']:
        actual=run('run','board.eidra','--project',m,'--engine',engine)['data']['value']
        assert actual==[trip('A',a,'B',b) for a,b in pairs]
    copy('reconcile')
    run('link','report.eidra','--units','batch,limits,entry','--out','flat.eidra',tool=old)
    for tool,path in [(old,'old.eib'),(new,'new.eib')]:
        run('compile','flat.eidra','--out',path,tool=tool)
    assert (root/'old.eib').read_bytes()==(root/'new.eib').read_bytes()
    assert run('run','old.eib')['data']==run('run','old.eib',tool=old)['data']
    print('timetable OK | 25 pairs + 4 service rows | route.trip#ordered | 1440 audited | old EIB identical')
