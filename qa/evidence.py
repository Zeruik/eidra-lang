"""Reproduce the receiving desk review in a fresh directory with trusted synthetic fixtures."""
from pathlib import Path
import hashlib, json, os, subprocess, sys, tempfile

if not __debug__:
    raise SystemExit('Assertions required')
exe=Path(sys.argv[1]).resolve()/('eidra.exe' if os.name=='nt' else 'eidra')
with tempfile.TemporaryDirectory(dir='.local',prefix='desk-') as tmp:
    root=Path(tmp)
    for f in Path('examples/receiving').glob('*'):
        (root/f.name).write_bytes(f.read_bytes())
    source=(root/'policy.eidra').read_bytes()
    data=(root/'desk.cases').read_bytes()
    broken=source.replace(b'if locked {',b'if locked && isOk(patch) {')
    weak=broken.replace(b'result == base',b'result == result')
    private=source.replace(b'return newer;',b'return older;')
    def review(src,rc,table=data,expect=None,target='policy.reconcile'):
        (root/'trial.eidra').write_bytes(src)
        args=[exe,'review','receiving.eidrap','--replace','policy=trial','--function','desk:'+target,'--cases','--json']
        if expect:
            args+=['--expect',expect]
        snapshot=lambda:{p.name:p.read_bytes() for p in root.iterdir()}
        before=snapshot()
        p=subprocess.run(args,input=table,capture_output=True,cwd=root,timeout=30)
        assert before==snapshot()
        assert p.returncode==rc,(p.returncode,rc,p.stdout[:360],p.stderr[:160])
        return json.loads(p.stdout)

    # Independent arithmetic for all listed requirements, never read from the policy.
    def expected(a,b,c,d,lock):
        if lock:
            return str(c-a) if 0<=a<=500 and 0<=c<=500 else 'invalid_lock'
        for label,n in [('cartons',a),('cartons',b),('inserts',c),('inserts',d)]:
            if not 0<=n<=500:
                return label+('_low' if n<0 else '_high')
        return str(d-b)
    for line in data.decode().splitlines()[1:]:
        key,a,b,c,d,lock,want,rule=line.split('\t')
        assert expected(int(a),int(b),int(c),int(d),lock=='true')==json.loads(want)

    for label,src,rc in [('normal',source,0),('wrong',broken,1),('weakened',weak,1),('private',private,1)]:
        report=review(src,rc)
        digest=report['data']['reportSha256']
        assert review(src,rc,expect=digest)['data']['matchesExpected']
        e=report['data']['evidence']
        assert e['oracle']['stdinSha256']==hashlib.sha256(data).hexdigest()
        assert e['behaviorEquivalent']==e['contractImplication']=='unknown'
        assert e['helperSourceChanged']==(label=='private')
        assert e['baselineReceiptOnCandidate']==('accepted' if not rc else 'rejected')
        if rc:
            assert e['replayDiagnostic']['code']=='E4100'
        assert e['before']['selectorDetail']['excludedByFirstFalse']=={'policy.reconcile#ready':8}
        after=e['after']
        finite=after['finite']
        if label!='private':
            assert all(t['exit']==0 for t in after['projectTests'])
        for engine in ('ref','vm'):
            rows={r['id']:r for r in after['cases'] if r['engine']==engine}
            assert len(rows)==6 and rows['equalDelta']['status']==('failed' if label=='private' else 'matched')
            if label=='wrong':
                assert finite['counterexample']['call']=='policy.reconcile(ok(0), error(a), true)'
                assert 'excludedByFirstFalse' not in after['selectorDetail']
                assert rows['lockedBoxes']['diagnostic']['obligation']=='policy.reconcile#keep'
                assert rows['lockedBoxes']['location']['unit']=='policy'
                assert rows['lockedBoxes']['diagnostic']['start']==dict(line=10,column=13)
            if label=='private':
                assert rows['applyUpdate']['diagnostic']['obligation']=='policy.reconcile#revise'
                assert rows['applyUpdate']['diagnostic']['start']==dict(line=11,column=13)
            if label=='weakened':
                assert finite['admissible']==24 and finite['status']=='proved-in-subset'
                assert e['impact']['contractEdits']==['policy.reconcile ensures']
                assert rows['lockedBoxes']['actual']=='"cartons_high"'
                assert rows['lockedCards']['actual']=='"inserts_low"'
                assert rows['lockedCards']['diagnostic']['code']=='E3105'
                for key in ('lockedBoxes','lockedCards'):
                    assert rows[key]['diagnostic']['start']==dict(line=3,column=4)
            if not rc:
                assert all(x['status']=='matched' for x in rows.values())
        print(label,finite['status'],finite['visited'],e['baselineReceiptOnCandidate'],digest,flush=True)
        if len(sys.argv)>2:
            with (Path(sys.argv[2])/(label+'.json')).open('xb') as out:
                out.write(json.dumps(report,ensure_ascii=False).encode())
    assert review(private,1,data.replace(b'Ignore',b'Discard'),digest)['diagnostic']['code']=='E3104'
    blind=review(private.replace(b'result == patch',b'result == result'),1)['data']['evidence']['after']
    assert all(x['status']==('failed' if x['id']=='applyUpdate' else 'matched') for x in blind['cases'])
    benign=review(source.replace(b'return newer;',b'return  newer;'),0)['data']['evidence']
    assert benign['helperSourceChanged'] and benign['replayDiagnostic']['code']=='E4101'
    h,row,*_=data.splitlines(keepends=True)
    many=h+b''.join(row.replace(b'lockedBoxes',('row'+str(i)).encode()) for i in range(32))
    review(source,0,many)
    for bad in [b'',h,h+row+row,many+row,data+b' '*16384,data.replace(b'a b',b'b a'),data.replace(b'501',b'0501'),data.replace(b'501',b'false'),data.replace(b'"1"',b'1'),data.replace(b'desk:',b'other:'),data+b'\xff']:
        assert review(source,2,bad)['diagnostic']['code']=='E3100'
    u=review(source,3,data.replace(b'policy.reconcile',b'intake.balance'),target='intake.balance')
    assert u['data']['evidence']['after']['finite']['status']=='proof_unknown'
    desk=root/'desk.eidra'
    desk.write_bytes(desk.read_bytes()+b'\nfn spin() -> Int { while true {} return 0; }\n')
    cap=review(source,3,b'oracle/1 desk:policy.reconcile spin\nx\t0\tBudget\ny\t0\tSkipped\n')
    for side in ['before','after']:
        rows=cap['data']['evidence'][side]['cases']
        assert [x['status'] for x in rows]==['incomplete','not-run']*2
        assert rows[0]['diagnostic']['code']==rows[2]['diagnostic']['code']=='E2001'
    print('32/33 cases, malformed input, table drift, proof_unknown and fuel stop OK')
