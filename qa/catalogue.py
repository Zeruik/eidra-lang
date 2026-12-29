"""Independent CSV catalogue checks."""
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
    copy('catalogue')
    m='exhibits.eidrap'
    entry=root/'catalogue.eidra'
    src=entry.read_text(encoding='utf8')
    run('project',m,tool=old,rc=1)
    run('link',entry.name,'--project',m,'--out','flat.eidra')
    assert run('verify','flat.eidra','--function','register.load',rc=3)['status']=='proof_unknown'
    for eng in ['vm','ref']:
        run('test',m,'--engine',eng)
    def pair():
        path=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',path)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return path,vm['value']
    path,base=pair()
    assert run('run',path,tool=old,rc=1)['diagnostic']['code']=='E3200'
    def encode(records, quoting=csv.QUOTE_MINIMAL):
        buf=io.StringIO(newline='')
        csv.writer(buf,quoting=quoting).writerows(records)
        return buf.getvalue()
    titles=['桥,影','灯"塔','🌠\n图','A\r\nB','\ufeffe\u0301',' a ','x\r','""']
    records=[[t,r,str(2000+i)] for i,t in enumerate(titles) for r in ['',',','\t东','west"']]
    doc=encode(records)
    assert list(csv.reader(io.StringIO(doc,newline=''),strict=True))==records
    def main(t,expr):
        body='fn main()->'+t+'{return '+expr+';}\n'
        entry.write_bytes((src[:src.index('fn main()')]+body+src[src.index('test fidelity'):]).encode())
        return pair()[1]
    def literal(x):
        return json.dumps(x,ensure_ascii=False)
    result=main('Result<List<Text>>','normalize('+literal(doc)+')')
    assert result=={'ok':[encode([row],csv.QUOTE_ALL)[:-2] for row in records]}
    for raw,code,row,field,pos in [('a"b','csv_quote',1,1,1),('🌠,a\r\n桥,"光"尾','csv_tail',2,2,10),
                                  ('a\rb','csv_cr',1,1,1),('"a\nb",\n,"c','csv_unclosed',2,2,10),('a,b','',0,0,0)]:
        issue=main('Record(code:Text,field:Int,offset:Int,row:Int)','csvIssue('+literal(raw)+')')
        assert issue==dict(code=code,row=row,field=field,offset=pos),issue
    entry.write_bytes(src.encode())
    module=root/'exhibit.eidra'
    module.write_bytes(module.read_bytes().replace(b'title: fields[0], room: fields[1]',b'title: fields[1], room: fields[0]'))
    mutated=pair()[1]
    assert len(mutated['ok'])==len(base['ok'])==3 and mutated!=base
    for eng in ['vm','ref']:
        failure=run('test',m,'--engine',eng,rc=1)
        assert 'title' in str(failure),failure
    entry.write_bytes(b'edition 1;\xff')
    assert run('check',entry.name,rc=1)['diagnostic']['code']=='E1001'
    print('CSV OK: 32 independent rows, 5 positions, swapped columns caught, UTF-8, old image identical, proof_unknown')
