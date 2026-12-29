"""Observable call boundaries using only generated book orders and local tools."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit('Assertions required')
tools=Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    def run(*args,rc=0,audit=False):
        tool='eidra-audit' if audit else 'eidra'
        cmd=[tools/(tool+('.exe' if os.name=='nt' else '')),*args]
        p=subprocess.run(cmd if audit else cmd+['--json'],cwd=root,capture_output=True,timeout=20)
        assert p.returncode==rc,(args,p.stdout[:600],p.stderr[:200])
        return json.loads(p.stdout)
    for f in Path('examples/bindery').iterdir():
        (root/f.name).write_bytes(f.read_bytes())
    def write(unit,s):
        (root/(unit+'.eidra')).write_bytes(s.encode())
    entry='counter.eidra'
    m='books.eidrap'
    source=(root/entry).read_text(encoding='utf8')
    price=(root/'price.eidra').read_text(encoding='utf8')
    order=(root/'order.eidra').read_text(encoding='utf8')
    def build():
        return run('build',m)['data']['entries'][0]['image']
    def project(engine,rc=0):
        return run('run',entry,'--project',m,'--engine',engine,rc=rc)
    def pair():
        a=project('ref')['data']
        b=run('run',build())['data']
        assert a.pop('engine')=='ref' and b.pop('engine')=='vm' and a==b
        return a['output'],a['value']
    for engine in ['ref','vm']:
        run('test',m,'--engine',engine)
    assert pair()==('pages\ncopies\n1 pages\npages\ncopies\naccepted\n2 16\npages\ncopies\n3 copies\npages\ncopies\naccepted\n4 75\n',91)

    # The explicit version uses the same strict provider only on its accepted path.
    expr='admit(-> price.quote, input("pages", pages), input("copies", copies))'
    manual=order.replace(expr,'checked(input("pages", pages), input("copies", copies))').replace('module order {','''module order {
    fn checked(p: Int, c: Int) -> IntResult {
        if p < 1 || p > 12 { return errInt("domain_1"); }
        if c < 1 || c > 5 { return errInt("domain_2"); }
        return okInt(price.quote(p, c));
    }''')
    grid=[(p,c) for p in range(14) for c in range(7)]
    schedule=', '.join('record(pages: %d, copies: %d)'%x for x in grid)
    testsrc=source[:source.index('[')]+ '['+schedule+source[source.index(']'):]
    write('counter',testsrc)
    expected=[]
    total=0
    for i,(p,c) in enumerate(grid,1):
        expected.extend(['pages','copies'])
        if not 1<=p<=12:
            answer='pages'
        elif not 1<=c<=5:
            answer='copies'
        else:
            amount=sum([3+p]*c)
            total+=amount
            answer=str(amount)
            expected.append('accepted')
        expected.append(f'{i} {answer}')
    oracle=('\n'.join(expected)+'\n',total)
    assert pair()==oracle
    write('order',manual)
    assert pair()==oracle
    # Duplicating the first evaluation changes only its visible trace.
    write('order',order.replace('try amount =','let extra = input("pages", pages); try amount ='))
    doubled=pair()
    assert doubled[1]==total and doubled[0].count('pages\n')-oracle[0].count('pages\n')==len(grid)
    write('counter',source)
    write('order',order)
    def linked(name):
        run('link',entry,'--project',m,'--out',name)
        return (root/name).read_bytes()
    linked('start.eidra')
    def verify(name,file):
        r=run('verify',name,'--function','price.quote','--out',file)
        assert r['status']=='proved-in-subset'
        assert run(name,'price.quote',file,audit=True)['receiptSha256']==r['data']['receiptSha256']
    verify('start.eidra','start.receipt.json')
    assert run('verify','start.eidra','--function','order.submit',rc=3)['status']=='proof_unknown'
    write('price',price.replace('result ==','result > 0 && result =='))
    linked('revised.eidra')
    stale=run('revised.eidra','price.quote','start.receipt.json',audit=True,rc=1)['diagnostic']
    assert stale['code']=='E4101' and 'only the source digest' in stale['message'],stale
    verify('revised.eidra','revised.receipt.json')
    assert pair()[1]==91

    def locate(raw,d):
        span=d['span']
        for k in ['start','end']:
            prefix=raw[:span[k]].decode()
            assert d[k]==dict(line=prefix.count('\n')+1,column=len(prefix.split('\n')[-1])+1),(d,k)
        return raw[span['start']:span['end']].decode()
    def fault(unit,code,marked,obligation=None):
        raw=(root/(unit+'.eidra')).read_bytes()
        a=project('ref',1)
        b=project('vm',1)
        assert a['diagnostic']==b['diagnostic'] and a['data']==b['data']
        assert a['data']==dict(entry='counter',unit=unit,unitSha256=hashlib.sha256(raw).hexdigest())
        d=a['diagnostic']
        assert d['code']==code and d.get('obligation')==obligation,d
        assert locate(raw,d)==marked,(locate(raw,d),marked)
        flat=linked('fault'+code+str(fault.n)+'.eidra')
        fault.n+=1
        image=run('run',build(),rc=1)
        assert image['sourceSha256']==hashlib.sha256(flat).hexdigest()
        e=image['diagnostic']
        assert e['code']==code and e.get('obligation')==obligation and locate(flat,e)==marked
    fault.n=0
    write('price',price)
    write('order',order.replace(expr,expr.replace('"copies", copies','"🌠", copies / 0')).replace('\n','\r\n'))
    fault('order','E2201','copies / 0')
    write('order',order.replace('try amount = '+expr,'let amount = price.quote(pages, copies)'))
    fault('price','E2100','pages','price.quote#domain.pages')
    write('order',order.replace('code == "domain_1" || ',''))
    fault('order','E2101','classified: match(result, .ok(n) -> n > 0, .err(code) -> code == "domain_2");','order.submit#classified')
    for client in [order,manual]:
        write('order',client)
        write('price',price.replace('ensures charge:', 'requires allowed: pages != 5;\n    ensures charge:'))
        fault('price','E2101','allowed: pages != 5;','price.quote#allowed')
        write('price',price.replace('return (pages + 3)','return (pages + 4)'))
        fault('price','E2101','charge: result == (pages + 3) * copies;','price.quote#charge')
        write('price',price.replace('fn quote','fn limit(x: Int in 1..4) -> Int { return x; }\n    fn quote').replace('return (pages + 3)','return (limit(pages) + 3)'))
        fault('price','E2100','x','price.limit#domain.x')
    # A source edit before an unchanged bad expression shifts all three coordinate systems.
    import runpy
    protocols=runpy.run_path(str(Path(__file__).with_name('protocols.py')))
    req=protocols['request']
    provider={'uri':'file:///synthetic/price.eidra'}
    caller={'uri':'file:///synthetic/order.eidra'}
    changed=price.replace('pages: Int in 1..12','pages: Text').replace('pages + 3','len(pages) + 3')
    for prefix in ['', 'let note = "🌠本"; ']:
        text=order.replace('try amount =',prefix+'try amount =').replace('\n','\r\n')
        write('order',text)
        write('price',changed)
        raw=text.encode()
        target='input("pages", pages)'
        for args in [('project',m),('link',entry,'--units','price,order','--out','never.eidra')]:
            report=run(*args,rc=1)
            assert report['data']['unit']=='order' and report['data']['unitSha256']==hashlib.sha256(raw).hexdigest()
            d=report['diagnostic']
            assert d['code']=='E1301' and locate(raw,d)==target,d
        assert not (root/'never.eidra').exists()
        line=text[:text.index(target)].count('\n')
        col=len(text.splitlines()[line].split(target)[0].encode('utf-16-le'))//2
        messages=[
            req('initialize',{'capabilities':{}},1),req('initialized'),
            req('textDocument/didOpen',{'textDocument':dict(provider,version=1,text=price)}),
            req('textDocument/didOpen',{'textDocument':dict(caller,version=1,text=text)}),
            req('textDocument/didChange',{'textDocument':dict(provider,version=2),'contentChanges':[{'text':changed}]}),
            req('textDocument/didChange',{'textDocument':dict(provider,version=3),'contentChanges':[{'text':price}]}),
            req('shutdown',ident=2),req('exit')]
        replies=protocols['call'](tools/('eidra.exe' if os.name=='nt' else 'eidra'),'lsp',messages)
        pushes=[x['params']['diagnostics'] for x in replies if x.get('method')=='textDocument/publishDiagnostics' and x['params']['uri']==caller['uri']]
        assert len(pushes)>=3 and not pushes[0] and not pushes[-1],pushes
        errors=[d for group in pushes for d in group]
        assert len(errors)==1 and errors[0]['code']=='E1301',errors
        assert errors[0]['range']==dict(start=dict(line=line,character=col),end=dict(line=line,character=col+len(target))),errors
    print('Provider edit OK: E1301 CLI byte span, scalar column, unit digest and LSP UTF-16 range, repair')
    print('Bindery OK',len(grid),'jobs',total,'total',fault.n,'fault locations, stale receipt, order.submit proof_unknown')
