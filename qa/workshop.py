"""Check checkout against a separately constructed set of raw fields and decisions."""
import csv, io, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new,old=[Path(x).resolve() for x in sys.argv[1:]]
folder=Path('examples/stationery')
hints={'duplicate':'item already accepted','integer':'enter an integer','name':'enter item',
       'range':'use 1..999','extra':'remove extra fields','missing':'add quantity'}

# Expected issues are a hand decision table. Use raw field boundaries, not
# find(value), which is ambiguous for repeated names and escaped quotes.
def fixture(rows, problems, accepted, units, separator='\n'):
    raw=''
    lines=[]
    for row,fields in enumerate(rows,1):
        if row>1:
            raw+=separator if isinstance(separator,str) else separator[row-2]
        offsets=[]
        for field in fields:
            if offsets:
                raw+=','
            offsets.append(len(raw))
            raw+=field
        offsets.append(len(raw))
        for col,code in sorted(problems.get(row,{}).items()):
            lines.append(f'R{row} C{col} @{offsets[col-1]} {code} - {hints[code]}')
    parsed=list(csv.reader(io.StringIO(raw,newline=''),strict=True))
    assert len(parsed)==len(rows)
    n=len(lines)
    lines.append(f'Accepted {accepted}/{len(rows)} | units {units} | issues {n}')
    return raw,'\n'.join(lines)+'\n',n

pen='"笔🌠,\n""蓝"""'
bad=fixture([[pen,'3'],['夹','x'],['夹','2'],[pen,'0','extra'],['','bad','extra'],['纸'],['盒','4']],
            {2:{2:'integer'},4:{3:'extra',1:'duplicate',2:'range'},5:{2:'integer',3:'extra',1:'name'},6:{2:'missing'}},
            3,9,['\r\n']+['\n']*5)
fixed=fixture([[pen,'3'],['尺','1'],['夹','2'],['墨','6'],['胶','5'],['纸','8'],['盒','4']],{},7,29,['\r\n']+['\n']*5)
for name,case in [('pending',bad),('repaired',fixed)]:
    assert (folder/(name+'.txt')).read_text(encoding='utf8')==case[1]
    assert json.dumps(case[0],ensure_ascii=False) in (folder/'shipment.eidra').read_text(encoding='utf8')

with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,rc=0):
        exe=tool/('eidra.exe' if os.name=='nt' else 'eidra')
        p=subprocess.run([exe,*args,'--json'],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:500],p.stderr)
        return json.loads(p.stdout)
    def copy(path):
        for f in path.iterdir():
            (root/f.name).write_bytes(f.read_bytes())
    copy(Path('examples/freight'))
    previous=run('build','freight.eidrap',tool=old)['data']['entries'][0]['image']
    assert run('run',previous)['data']==run('run',previous,tool=old)['data']
    copy(folder)
    m='checkout.eidrap'
    entry=root/'checkout.eidra'
    source=entry.read_bytes()
    run('project',m,tool=old,rc=1)
    run('link',entry.name,'--project',m,'--out','flat.eidra')
    assert run('verify','flat.eidra','--function','ledger.audit',rc=3)['status']=='proof_unknown'
    for engine in ['vm','ref']:
        run('test',m,'--engine',engine)
    def pair():
        path=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',path)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm['output'],vm['value']
    assert pair()==bad[1:]
    entry.write_bytes(source.replace(b'shipment.pending()',b'shipment.repaired()',1))
    assert pair()==fixed[1:]
    entry.write_bytes(source)
    ledger=root/'ledger.eidra'
    original=ledger.read_bytes()
    ledger.write_bytes(original.replace(b'prior.units > 0 && ',b''))
    mutant=pair()
    assert 'R3 C1 @19 duplicate' in mutant[0] and mutant[1]==9,mutant
    for engine in ['vm','ref']:
        assert 'corrected' in str(run('test',m,'--engine',engine,rc=1))
    ledger.write_bytes(original)
    a,b=b'explain(row.item)',b'explain(row.quantity)'
    entry.write_bytes(source.replace(a,b'PLACE').replace(b,a).replace(b'PLACE',b))
    swapped=pair()
    assert swapped[1]==8 and sorted(swapped[0].splitlines())==sorted(bad[1].splitlines()) and swapped!=bad[1:]
    entry.write_bytes(source)
    shipment=root/'shipment.eidra'
    template=shipment.read_text(encoding='utf8')
    def inject(raw):
        # Only bounded synthetic strings, encoded as one literal in the isolated copy.
        text=template.replace(json.dumps(bad[0],ensure_ascii=False),json.dumps(raw,ensure_ascii=False),1)
        shipment.write_bytes(text.encode())
        return pair()
    label='"🌿""A,\r\nB"'
    independent=fixture([[label,'x'],[label,'999'],[label,'1000','bad'],['é','1'],['e\u0301','2'],['""']],
                        {1:{2:'integer'},3:{1:'duplicate',2:'range',3:'extra'},6:{1:'name',2:'missing'}},3,1002,'\r\n')
    assert inject(independent[0])==independent[1:]
    truncated='a,x\n'+label+',"open'
    assert inject(truncated)==(f'R2 C2 @{len(truncated)} csv_unclosed - check CSV syntax\n',1)
    assert inject('')==('Document rejected - empty\n',1)
    assert inject('a,1\n'*65)==('Document rejected - batch\n',1)
    assert inject('a,1\n'*64)==fixture([['a','1']]*64,{i:{1:'duplicate'} for i in range(2,65)},1,1)[1:]
    assert inject(',x,z\n'*64)==fixture([['','x','z']]*64,{i:{1:'name',2:'integer',3:'extra'} for i in range(1,65)},0,0)[1:]
    wide=[['1']*64 for _ in range(64)]
    limit=fixture(wide,{i:{3:'extra'} for i in range(1,65)},0,0)
    assert inject(limit[0])==limit[1:]
    assert inject(limit[0]+',1')==('Document rejected - csv_cells\n',1)
    print('Checkout OK: 8 -> 0 issues, 9 -> 29 units, 2 mutants, independent CRLF, 192 diagnostics, 0.16 image, proof_unknown')
