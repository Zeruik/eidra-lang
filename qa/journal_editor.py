"""Use Linux Vim quickfix and Eidra stdio separately. Requires Vim and the trusted native bin folder."""
from pathlib import Path
import json,subprocess,sys,tempfile
sys.path.insert(0,str(Path('qa').resolve()))
from protocols import call,request
if not __debug__: raise SystemExit('Assertions required')
exe=Path(sys.argv[1]).resolve()/'eidra'
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    wd=Path(tmp)
    for p in Path('examples/journal').glob('*.eidra*'):
        (wd/p.name).write_bytes(p.read_bytes())
    path=wd/'posting.eidra'
    original=path.read_bytes()
    path.write_bytes(original.replace(b'agrees(i, raw,',b'agrees(i, i,'))
    uri='file:///journal/'
    def session():
        messages=[request('initialize',{},1),request('initialized')]
        for file in ('counts.eidra','policy.eidra','posting.eidra'):
            messages.append(request('textDocument/didOpen',dict(textDocument=dict(uri=uri+file,version=1,text=(wd/file).read_text(encoding='utf8')))))
        at=dict(textDocument=dict(uri=uri+path.name),position=dict(line=15,character=30))
        messages.extend([request('textDocument/definition',at,2),request('shutdown',{},3),request('exit')])
        replies=call(exe,'lsp',messages)
        ds=[m['params']['diagnostics'] for m in replies if m.get('params',{}).get('uri')==uri+path.name]
        return ds[-1],next(m['result'] for m in replies if m.get('id')==2)
    errors,_=session()
    assert errors[0]['code']=='E1301'
    (wd/'diagnostic.json').write_text(json.dumps(errors[0]))
    subprocess.run(['vim','-Nu','NONE','-i','NONE','-n','-es','-V1','-S',Path('qa/journal.vim').resolve(),path.name],cwd=wd,timeout=20,check=True)
    assert path.read_bytes()==original
    errors,target=session()
    assert not errors and target['uri']==uri+'policy.eidra'
    subprocess.run([exe,'test','journal.eidrap'],cwd=wd,check=True,timeout=15)
    print((wd/'edit.json').read_text().strip(),target['uri'])
