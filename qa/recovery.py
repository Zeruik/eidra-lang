"""Independent CSV recovery checks."""
import csv, io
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
    copy('freight')
    image=run('build','freight.eidrap',tool=old)['data']['entries'][0]['image']
    original=(root/image).read_bytes()
    assert run('run',image)['data']['output']=='cents 165\n'
    (root/image).unlink()
    image=run('build','freight.eidrap')['data']['entries'][0]['image']
    assert (root/image).read_bytes()==original
    copy('stationery')
    m='orders.eidrap'
    entry=root/'orders.eidra'
    src=entry.read_text(encoding='utf8')
    run('project',m,tool=old,rc=1)
    run('link',entry.name,'--project',m,'--out','flat.eidra')
    assert run('verify','flat.eidra','--function','intake.review',rc=3)['status']=='proof_unknown'
    for eng in ['ref','vm']:
        run('test',m,'--engine',eng)
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',image)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm['value']
    base=pair()
    assert [(x['code'],x['offset']) for x in base['ok']]==[
        ('',0),('integer',12),('',14),('duplicate',18),('missing',28),('extra',33),('range',37),('',39)]
    def execute(doc,raw=False):
        signature='intake.Report'
        op='audit'
        if raw:
            op='csvTable'
            signature='Result<List<table.Cell>>'
        body='fn main()->'+signature+'{return '+op+'('+json.dumps(doc,ensure_ascii=False)+');}\n'
        entry.write_bytes((src[:src.index('fn main()')]+body).encode())
        return pair()
    # Construct spans from independently serialized fields, never by parsing with Eidra.
    def quote(x):
        buf=io.StringIO(newline='')
        csv.writer(buf,quoting=csv.QUOTE_ALL).writerow([x])
        return buf.getvalue()[:-2]
    records=[['蓝🌠\n"印",纸','3'],['册','bad'],['册','2'],['蓝🌠\n"印",纸','2'],['','4'],
             ['夹'],['夹','4',''],['尺','1000'],['é','999'],['e\u0301','1'],['\r\n','0'],['笔','1']]
    cells=[]
    doc=''
    by_row=[]
    for i,row in enumerate(records,1):
        if i>1:
            doc+='\r\n' if i%2 else '\n'
        by_row.append([])
        for j,v in enumerate(row,1):
            if j>1:
                doc+=','
            start=len(doc)
            doc+=quote(v)
            cells.append(dict(row=i,field=j,offset=start,end=len(doc),value=v))
            by_row[-1].append(cells[-1])
    assert list(csv.reader(io.StringIO(doc,newline=''),strict=True))==records
    assert execute(doc,True)=={'ok':cells}
    expected=[]
    for row,(code,f) in enumerate([('',1),('integer',2),('',1),('duplicate',1),('name',1),
                                  ('missing',2),('extra',3),('range',2),('',1),('',1),('range',2),('',1)],1):
        line=by_row[row-1]
        offset=line[-1]['end'] if code=='missing' else line[f-1]['offset']
        expected.append(dict(row=row,field=f,offset=offset,code=code))
    assert execute(doc)=={'ok':expected}
    assert execute(doc+'\n"x')=={'error':'csv_unclosed'}
    assert execute('')=={'error':'empty'}
    assert len(execute('a,1\n'*64)['ok'])==64
    unique=execute(''.join(str(i)+',1\n' for i in range(64)))['ok']
    assert len(unique)==64 and all(not x['code'] for x in unique)
    assert execute('a,1\n'*65)=={'error':'batch'}
    entry.write_bytes(src.encode())
    intake=root/'intake.eidra'
    initial=intake.read_bytes()
    intake.write_bytes(initial.replace(b'prior.code == "" && ',b''))
    mutant=pair()['ok']
    assert mutant[2]['code']=='duplicate' and len(mutant)==len(base['ok'])
    for eng in ['ref','vm']:
        assert 'repaired' in str(run('test',m,'--engine',eng,rc=1))
    intake.write_bytes(initial.replace(b'csvTable(source)',b'csvRows(source)'))
    error=run('project',m,rc=1)
    assert error['diagnostic']['code']=='E1301' and error['data']['unit']=='intake',error
    print('Recovery OK: 24 scalar spans, 12 decisions, 64/65, rejected key mutant, E1301, proof_unknown')
