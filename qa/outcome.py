"""Offline installed acceptance for finite outcome tables."""
import json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")

bin_dir = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as folder:
    root = Path(folder)
    def cli(*args, rc=0, audit=False):
        tool = 'eidra-audit' if audit else 'eidra'
        exe = bin_dir / (tool + ('.exe' if os.name == 'nt' else ''))
        run = subprocess.run([exe, *args, *([] if audit else ['--json'])],
                             capture_output=True, cwd=root, timeout=15)
        assert run.returncode == rc, (args, run.stdout, run.stderr)
        return json.loads(run.stdout)

    def source(name, text):
        (root / (name+'.eidra')).write_bytes(text.encode())

    def compare(name, error=None, extra=()):
        src = name+'.eidra'
        cli('compile', src)
        reports = []
        for file, engine in [(src,'ref'),(name+'.eib','vm')]:
            r = cli('run', file, '--engine', engine, *extra, rc=int(error is not None))
            if error:
                assert r['diagnostic']['code'] == error, r
            else:
                assert r['data'].pop('engine') == engine
            reports.append(r)
        assert reports[0] == reports[1], reports
        return reports[0].get('data')

    from itertools import product
    from collections import Counter
    app,policy=[Path('examples/returns',name+'.eidra').read_text(encoding='utf8') for name in ['returns','deposit']]
    source('returns',app)
    source('deposit',policy)
    cli('link','returns.eidra','--units','deposit','--out','linked.eidra')
    data=compare('linked')
    assert data['value']==525 and data['output']=='1 500 cents\n2 empty\n3 late\n4 damaged\n5 review\n6 25 cents\n'
    for filename,engine in [('linked.eidra','ref'),('linked.eib','vm')]:
        cli('test',filename,'--engine',engine)
    target='deposit.refund'
    rule='finite-int-result/1'
    def issue(unit):
        r=cli('verify',unit+'.eidra','--function',target,'--out',unit+'.receipt.json')
        assert r['status']=='proved-in-subset' and r['data']['rule']==rule
        receipt=unit+'.receipt.json'
        a=cli(unit+'.eidra',target,receipt,audit=True)
        assert a['rule']==rule and a['receiptSha256']==r['data']['receiptSha256']
        return json.loads((root/receipt).read_bytes())
    rec=issue('linked')
    assert issue('deposit')['rows']==rec['rows']
    def oracle(day,cups,damaged):
        if day<0: return '-'
        if cups==0: return 'error(empty)'
        if day>30: return 'error(late)'
        if damaged: return 'error(damaged)'
        return f'ok({25*cups})'
    expected=[oracle(*args) for args in product(range(-1,32),range(21),[False,True])]
    assert rec['rows']==expected and rec['admissible']==1344
    assert len(expected)==1386 and expected.count('-')==42
    counts=Counter('ok' if v.startswith('ok(') else v for v in expected)
    assert counts['ok']==620 and counts['error(empty)']==64 and counts['error(late)']==40 and counts['error(damaged)']==620
    print('tagged rows',dict(counts))
    for kind in ('rule','tag','code','amount','excluded','truncated'):
        altered=json.loads(json.dumps(rec))
        rows=altered['rows']
        if kind=='rule': altered['rule']='finite-int-bool/1'
        if kind=='tag': rows[42]='ok(0)'
        if kind=='code': rows[42]='error(late)'
        if kind=='amount': rows[44]='ok(24)'
        if kind=='excluded': rows[0]='error(empty)'
        if kind=='truncated': rows.pop()
        (root/'bad.receipt.json').write_bytes((json.dumps(altered,separators=(',',':'))+'\n').encode())
        assert cli('linked.eidra',target,'bad.receipt.json',rc=1,audit=True)['diagnostic']['code']=='E4100'
    a,b,c=[policy.index(x) for x in ['        if cups == 0','        if days > 30','        if damaged']]
    mutant=policy[:a]+policy[b:c]+policy[a:b]+policy[c:]
    source('wrong',mutant)
    r=cli('verify','wrong.eidra','--function',target,'--out','wrong.receipt.json',rc=1)
    assert r['data']['counterexample']['call']=='deposit.refund(31, 0, false)'
    assert not (root/'wrong.receipt.json').exists()
    cli('replay','wrong.eidra','--function',target,'--out','regression.eidra')
    cli('compile','regression.eidra')
    for filename,engine in [('regression.eidra','ref'),('regression.eib','vm')]:
        assert cli('test',filename,'--engine',engine,rc=1)['diagnostic']['obligation']=='deposit.refund#settlement'
    changed=mutant.replace('cups == 0 && code','cups == 0 && days <= 30 && code').replace('cups > 0 && days > 30','days > 30')
    source('changed',changed)
    other=issue('changed')
    assert all(x==y for x,y in zip(rec['rows'],other['rows']) if x.startswith('ok(') or y.startswith('ok('))
    diff=cli('compare','deposit.eidra','changed.eidra','--function',target,rc=4)['data']['comparison']
    assert diff['inputs']==dict(days=31,cups=0,damaged=False)
    assert diff['before']=='error(empty)' and diff['after']=='error(late)'
    source('unsupported',policy.replace('code == "empty"','len(code)==5'))
    unknown=cli('verify','unsupported.eidra','--function',target,'--out','never.receipt.json',rc=3)
    assert unknown['status']=='proof_unknown' and unknown['data']['visited']==0
    assert not (root/'never.receipt.json').exists()
    print('outcome OK | tampering, priority counterexample, replay, comparison, unknown')
