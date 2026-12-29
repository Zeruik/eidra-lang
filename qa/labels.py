"""Offline loans replay. Pass the development bin directory."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
new=Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,tool=new,audit=False,rc=0):
        name='eidra-audit' if audit else 'eidra'
        exe=tool/(name+('.exe' if os.name=='nt' else ''))
        p=subprocess.run([exe,*args,*([] if audit else ['--json'])],cwd=root,capture_output=True,timeout=25)
        assert p.returncode==rc,(args,p.stdout[:550],p.stderr[:150])
        return json.loads(p.stdout)
    def copy(name):
        for f in Path('examples',name).iterdir():
            (root/f.name).write_bytes(f.read_bytes())

    copy('loans')
    m='library.eidrap'
    entry=root/'desk.eidra'
    caller=root/'circulation.eidra'
    provider=root/'fines.eidra'
    source=caller.read_bytes()
    tariff=provider.read_bytes()
    desk=entry.read_bytes()
    labels=b'days = late, books = count'
    bare=source.replace(labels,b'late, count')
    swapped=tariff.replace(b'days: Int in 1..7, books: Int in 1..7',b'books: Int in 1..7, days: Int in 1..7')
    def pair():
        image=run('build',m)['data']['entries'][0]['image']
        assert run('build',m)['data']['entries'][0]['status']=='unchanged'
        vm=run('run',image)['data']
        ref=run('run',entry.name,'--project',m,'--engine','ref')['data']
        assert vm.pop('engine')=='vm' and ref.pop('engine')=='ref' and vm==ref
        return vm
    baseline=pair()
    assert baseline['value']==['80','50','domain_1','0','domain_2']
    for eng in ['ref','vm']:
        run('test',m,'--engine',eng)
    def link(dst):
        run('link',entry.name,'--project',m,'--out',dst)
    link('a.eidra')
    target='fines.amount'
    receipt='a.receipt.json'
    assert run('verify','a.eidra','--function',target,'--out',receipt)['status']=='proved-in-subset'
    run('a.eidra',target,receipt,audit=True)
    assert run('verify','a.eidra','--function','circulation.quote',rc=3)['status']=='proof_unknown'
    grid=[(d,b) for d in range(9) for b in range(9)]
    expected=['domain_1' if not 1<=d<=7 else 'domain_2' if not 1<=b<=7
              else str(sum(10 for book in range(b) for day in range(1,d))) for d,b in grid]
    start=desk.index(b'[line(')
    entry.write_bytes(desk[:start]+b'['+','.join(f'line({d},{b})' for d,b in grid).encode()+desk[desk.index(b']',start):])
    assert pair()['value']==expected
    entry.write_bytes(desk)
    (root/'trial.eidra').write_bytes(swapped)
    def preview(rc):
        r=run('project',m,'--replace','fines=trial',rc=rc)['data']
        assert r['behavior']=='unknown' and r['changes'][0]['changes']==['parameter-1-name','parameter-2-name']
        assert provider.read_bytes()==tariff
        return r['entries'][0]
    assert preview(1)['diagnostic']['code']=='E1332'
    wrong=source.replace(labels,b'books = count, days = late')
    caller.write_bytes(wrong)
    r=run('project',m,rc=1)
    span=r['diagnostic']['span']
    assert r['diagnostic']['code']=='E1332' and wrong[span['start']:span['end']]==b'books'
    assert r['data']['unit']=='circulation' and r['data']['unitSha256']==hashlib.sha256(wrong).hexdigest()
    caller.write_bytes(source.replace(labels,b'days = count, books = late'))
    bad=pair()
    assert bad['value'][:2]==['50','80']
    for eng in ['ref','vm']:
        fail=run('test',m,'--engine',eng,rc=1)
        assert 'fiveDays' in json.dumps(fail),fail
    caller.write_bytes(bare)
    assert pair()==baseline
    link('b.eidra')
    assert run('b.eidra',target,receipt,audit=True,rc=1)['diagnostic']['code']=='E4101'
    assert preview(0)['status']=='compiled'
    provider.write_bytes(swapped)
    assert bad['value']==['50','80','domain_1','60','domain_1']
    assert pair()['value']==['50','80','domain_1','60','domain_2']
    print('Loans OK: 81 pairs, provider and caller order, wrong RHS, positional drift, E4101, proof_unknown')
    import runpy
    protocol=runpy.run_path(str(Path(__file__).with_name('protocols.py')))
    req=protocol['request']
    lib={'uri':'file:///synthetic/fines.eidra'}
    user={'uri':'file:///synthetic/circulation.eidra'}
    # A plain module permits single-document rename. Linked expose files already decline it.
    tariff=tariff.replace(b'expose amount;',b'')
    pos={'line':3,'character':tariff.decode().splitlines()[3].index('days:')+1}
    swapped=swapped.replace(b'expose amount;',b'')
    local={'uri':'file:///synthetic/single.eidra'}
    one='edition 1;fn f(days:Int)->Int{return days;}fn main()->Int{let days=5;return f(days=days);}'
    messages=[
        req('initialize',{'capabilities':{}},1),req('initialized'),
        req('textDocument/didOpen',{'textDocument':dict(lib,version=1,text=tariff.decode())}),
        req('textDocument/didOpen',{'textDocument':dict(user,version=1,text=source.decode())}),
        req('textDocument/rename',dict(textDocument=lib,position=pos,newName='duration'),2),
        req('textDocument/didChange',dict(textDocument=dict(lib,version=2),contentChanges=[{'text':swapped.decode()}])),
        req('textDocument/didChange',dict(textDocument=dict(lib,version=3),contentChanges=[{'text':tariff.decode()}])),
        req('textDocument/didOpen',{'textDocument':dict(local,version=1,text=one)}),
        req('textDocument/rename',dict(textDocument=local,position=dict(line=0,character=one.index('days=days')+1),newName='duration'),4),
        req('shutdown',ident=3),req('exit')]
    replies=protocol['call'](new/('eidra.exe' if os.name=='nt' else 'eidra'),'lsp',messages)
    rename=next(x for x in replies if x.get('id')==2)
    assert 'labelled' in rename.get('error',{}).get('message',''),rename
    edits=next(x for x in replies if x.get('id')==4)['result']['changes'][local['uri']]
    assert sorted(e['range']['start']['character'] for e in edits)==[one.index('days:'),one.index('days;'),one.index('days=days')],edits
    pushes=[x['params']['diagnostics'] for x in replies if x.get('method')=='textDocument/publishDiagnostics' and x['params']['uri']==user['uri']]
    assert not pushes[0] and not pushes[-1] and [d['code'] for group in pushes for d in group]==['E1332'],pushes
    print('LSP: unsafe provider rename refused, caller invalidated and repaired')
