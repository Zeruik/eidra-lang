"""Replay fresh observations from a trusted installation without writing project files."""
import os, sys, json, subprocess, tempfile
from pathlib import Path
if not __debug__:
    raise SystemExit('Assertions required')
exe=Path(sys.argv[1]).resolve()/('eidra.exe' if os.name=='nt' else 'eidra')
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    root=Path(tmp)
    for src in Path('examples/loom').glob('*.eidra*'):
        (root/src.name).write_bytes(src.read_bytes())
    plan='cloth=nextcloth,bundles=nextbundles'
    broken='cloth=nextcloth,bundles=double'
    def files():
        return {p.name:p.read_bytes() for p in root.iterdir()}
    def run(which=plan, name='dispatch:cloth.count', rc=0, expect=None):
        args=[exe,'review','loom.eidrap','--replace',which,'--function',name,'--json']
        if expect:
            args+=['--expect',expect]
        before=files()
        p=subprocess.run(args,cwd=root,timeout=30,capture_output=True)
        assert before==files()
        assert p.returncode==rc,(args,p.stdout[-500:],p.stderr)
        return json.loads(p.stdout)
    good=run()
    digest=good['data']['reportSha256']
    rev=run('bundles=nextbundles,cloth=nextcloth',expect=digest)
    assert rev['data']['matchesExpected'] and rev['data']['evidence']==good['data']['evidence']
    assert run(name='missing:cloth.count',rc=2)['exit']==2
    assert run(expect='wrong',rc=2)['exit']==2
    for which,code in [('cloth=nextcloth','E1301'),('bundles=nextbundles','E1314')]:
        e=run(which,rc=1)['data']['evidence']
        assert not e['impact']['accepted'] and e['after'] is None and e['rejection']['code']==code
    unknown=run(name='dispatch:bundles.pairs',rc=3)
    assert unknown['status']=='incomplete' and unknown['data']['evidence']['after']['finite']['status']=='proof_unknown'
    bad=run(broken,rc=1)
    assert run(broken,rc=1,expect=bad['data']['reportSha256'])['data']['matchesExpected']
    e=bad['data']['evidence']
    assert e['behaviorEquivalent']==e['contractImplication']=='unknown'
    assert e['impact']['accepted'] and e['baselineReceiptOnCandidate']=='rejected'
    for side in ['before','after']:
        f=e[side]['finite']
        assert f['status']=='proved-in-subset' and f['admissible']==f['domainSize']==101
        assert len(f['receiptSha256'])==64
    assert all(t['exit']==0 for t in e['before']['projectTests'])
    assert [t['command'] for t in e['after']['projectTests']]==['test:ref','test:vm']
    for t in e['after']['projectTests']:
        assert t['diagnostic']['obligation']=='batch#exact' and t['diagnostic']['start']['line']==6
    path=root/'nextcloth.eidra'
    saved=path.read_bytes()
    path.write_bytes(saved+b'\n')
    assert run(expect=digest,rc=1)['diagnostic']['code']=='E3104'
    path.write_bytes(saved.replace(b'return cm / 25;',b'return 0;'))
    assert run(rc=1)['data']['evidence']['after']['finite']['counterexample']['call']=='cloth.count(25)'
    path.write_bytes(saved)
    assert run(expect=digest)['data']['matchesExpected']
    print('review OK | stale, unknown, structural failures, both engines, finite witness, exact replay',digest)
