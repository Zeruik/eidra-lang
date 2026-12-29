"""Compare the installed room planner with an independent booking table."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new, old = [Path(x).resolve() for x in sys.argv[1:]]
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root = Path(tmp)
    def run(*args, tool=new, rc=0):
        exe = tool/('eidra.exe' if os.name == 'nt' else 'eidra')
        p = subprocess.run([exe, *args, '--json'], cwd=root, capture_output=True, timeout=25)
        assert p.returncode == rc, (args, p.stdout[:550], p.stderr)
        return json.loads(p.stdout)
    def copy(folder):
        for f in Path('examples',folder).iterdir():
            (root/f.name).write_bytes(f.read_bytes())
    copy('cutlist')
    image=run('build','work.eidrap',tool=old)['data']['entries'][0]['image']
    original=(root/image).read_bytes()
    assert run('run',image)['data']['value']['left']==20
    (root/image).unlink()
    image=run('build','work.eidrap')['data']['entries'][0]['image']
    assert (root/image).read_bytes()==original
    copy('rooms')
    m='rooms.eidrap'
    desk=root/'desk.eidra'
    src=desk.read_text()
    def write(body):
        desk.write_bytes(body.encode())
    run('project',m,tool=old,rc=1)
    run('link','desk.eidra','--project',m,'--out','flat.eidra')
    run('fmt','flat.eidra','--out','pretty.eidra')
    run('fmt','pretty.eidra','--check')
    for name in ['venue.find','times.slot','booking.reserve']:
        assert run('verify','flat.eidra','--function',name,rc=3)['status']=='proof_unknown'
    for eng in ['vm','ref']:
        run('test',m,'--engine',eng)
    def pair():
        path=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',path)['data']
        ref=run('run','desk.eidra','--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return path,vm
    path,base=pair()
    assert base['value']==2
    assert run('run',path,tool=old,rc=1)['diagnostic']['code']=='E3200'
    assert run('run','pretty.eidra')['data']['output']==base['output']
    for eng in ['vm','ref']:
        args=('run','flat.eidra','--engine',eng,'--fuel')
        assert run(*args,str(base['steps']))['data']['value']==2
        assert run(*args,str(base['steps']-1),rc=1)['diagnostic']['code']=='E2001'
    # Explicit tables for unusual spellings and precedence, then a numeric grid.
    cases={'Elm|18':'shape','Ash|x|0|9':'room','Oak||1|2':'empty','Elm|018|2|3':'syntax',
           'Oak|18|1|9223372036854775808':'overflow','Oak|17|x|1':'syntax',
           'Elm|35|2|x':'span','Elm|36|1|x':'start','Oak|18|1|0':'capacity'}
    for name,seats in [('Oak',8),('Elm',16)]:
        for start in [17,18,35,36]:
            for span in [0,1,2,18]:
                for people in [1,seats,seats+1]:
                    cases[f'{name}|{start}|{span}|{people}']=(
                        'start' if start not in range(18,36) else 'span' if span<=0 or start+span>36
                        else 'capacity' if people>seats else f'{name} {start*30}-{(start+span)*30} seats {people}')
    write(src[:src.index('[')]+json.dumps(list(cases))+src[src.index(']')+1:])
    _,matrix=pair()
    assert matrix['output']==''.join(f'{i} {v}\n' for i,v in enumerate(cases.values(),1))
    assert matrix['value']==sum(' ' in v for v in cases.values())
    def single(line):
        write('edition 1; import booking; fn main()->booking.Decision{return booking.reserve('+json.dumps(line)+');}')
        return pair()[1]['value']
    assert single('Elm|35|1|16')=={'ok':{'room':{'label':'Elm','seats':16},'slot':{'start':35,'finish':36},'people':16}}
    assert single('Ash|x|0|9')=={'error':'room'}
    lib=root/'booking.eidra'
    normal=lib.read_text()
    room='try room = venue.find(fields[0]);'
    slot='try slot = times.slot(fields[1], fields[2]);'
    lib.write_bytes(normal.replace(room,'TEMP').replace(slot,room).replace('TEMP',slot).encode())
    assert single('Ash|x|0|9')=={'error':'syntax'}
    write(src)
    for eng in ['vm','ref']:
        d=run('test',m,'--engine',eng,rc=1)['diagnostic']
        assert d['obligation'].endswith('#precedence'),d
    lib.write_bytes(normal.replace('why != ""','why != "room"').encode())
    for eng in ['vm','ref']:
        d=run('run','desk.eidra','--project',m,'--engine',eng,rc=1)['diagnostic']
        assert d['obligation']=='booking.reserve#fits',d
    print('rooms OK',len(cases),matrix['value'],'successes, old image identical, room vs syntax, propagation postcondition, proof_unknown')
