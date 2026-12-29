"""Pass an installed VS Code executable. Use a fresh checkout with a built bin directory."""
from pathlib import Path
import json,os,shutil,subprocess as sp,sys
exe=Path(sys.argv[1]).resolve(strict=True)
root=Path.cwd()
cases={'closinghost':'closing','stockhost':'stock','packinghost':'packing','receivinghost':'receiving','evidencehost':'receiving'}
for test in [sys.argv[2] if len(sys.argv)>2 else 'closinghost']:
 example=cases[test]
 d=root/'.local'/test
 if test=='evidencehost' and d.exists():
    import tempfile
    d=Path(tempfile.mkdtemp(dir=root/'.local',prefix='host-'))
 profile=d/'profile'
 (profile/'User').mkdir(parents=True)
 (d/'extensions').mkdir()
 for f in (root/'examples'/example).iterdir():
    shutil.copy(f,d/f.name)
 if test=='evidencehost':
    opts_dir=str(d)
    sp.run([sys.executable,'-I','-B','qa/evidence.py',sys.argv[3],d],check=True)
 settings={'eidra.executable':str((Path(sys.argv[3]).resolve() if len(sys.argv)>3 else root/'bin')/('eidra.exe' if os.name=='nt' else 'eidra')),'workbench.startupEditor':'none','extensions.autoCheckUpdates':False,'extensions.autoUpdate':False,'update.mode':'none','telemetry.telemetryLevel':'off','chat.disableAIFeatures':True}
 (profile/'User/settings.json').write_text(json.dumps(settings),encoding='utf8')
 args=[exe,'--user-data-dir='+str(profile),'--extensions-dir='+str(d/'extensions'),'--disable-extensions','--disable-workspace-trust','--skip-welcome','--skip-release-notes','--disable-gpu','--extensionDevelopmentPath='+str(root/'editors/vscode'),'--extensionTestsPath='+str(root/'qa'/(test+'.test.js')),'--new-window']
 opts={}
 if test=='evidencehost':
    opts['env']=dict(os.environ,EIDRA_CASE_HOST=opts_dir)
 if os.name=='nt':
    si=sp.STARTUPINFO()
    si.dwFlags|=sp.STARTF_USESHOWWINDOW
    si.wShowWindow=0
    opts['startupinfo']=si
 with (d/'host.log').open('wb') as log:
    r=sp.run(args,stdout=log,stderr=sp.STDOUT,timeout=115,**opts)
 report=json.loads((d/(test+'.json')).read_bytes())
 print(test,r.returncode,report['version'],report.get('success'),len(report['steps']),flush=True)
 expected='E2101' if test in ('receivinghost','evidencehost') else 'E1301'
 assert r.returncode==0 and report['success'] and any(expected in step for step in report['steps'])
 assert any('proof_unknown' in step for step in report['steps'])
