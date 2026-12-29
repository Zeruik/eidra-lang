'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=process.env.EIDRA_CASE_HOST;
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'evidencehost.json'),JSON.stringify(report,null,2));
 try {
  const began=Date.now();
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
  report.activationMs=Date.now()-began;save();
  const open=name=>v.workspace.openTextDocument(path.join(dir,name+'.eidra'));
  async function wait(doc,code){
   for(let i=0;i<150;i++){
    const ds=v.languages.getDiagnostics(doc.uri).filter(x=>x.source==='eidra');
    if(code?ds.some(x=>x.code===code):!ds.length) {
     report.steps.push([path.basename(doc.fileName),code||'clean']);save();return;
    }
    await new Promise(r=>setTimeout(r,100));
   }
   throw Error('Diagnostic timeout '+code);
  }

  const doc=await open('intake');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  const lib=await open('policy');
  for(const name of ['cartons','inserts']) await open(name);
  await wait(doc,null);
  const original=doc.getText();
  async function inspect(use,offset,target,decl,detail){
    const pos=doc.positionAt(original.indexOf(use)+offset);
    const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',doc.uri,pos);
    assert.ok(defs.length,decl); const d=defs[0],uri=d.targetUri||d.uri;
    assert.equal(uri.toString(),target.uri.toString());
    assert.equal(target.getText(d.targetSelectionRange||d.range),decl);
    const hs=await v.commands.executeCommand('vscode.executeHoverProvider',doc.uri,pos);
    assert.ok(hs.some(h=>h.contents.some(s=>s.value.includes(detail))));
    report.steps.push('definition and hover '+decl);save();
  }


  await inspect('policy.reconcile(boxes',8,lib,'reconcile','T = cartons.Count] ensures keep ensures revise');
  await inspect('policy.reconcile(cards',8,lib,'reconcile','T = inserts.Count] ensures keep ensures revise');
  const pos=doc.positionAt(original.indexOf('fn balance')+3);
  editor.selection=new v.Selection(pos,pos);
  const verify=()=>v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal((await verify()).verification.status,'proof_unknown');
  report.steps.push('balance proof_unknown');save();
  const ed=await v.window.showTextDocument(lib,{preview:false});
  const body=lib.getText();
  async function policy(){
    const start=lib.positionAt(lib.getText().indexOf('fn reconcile')+3);
    ed.selection=new v.Selection(start,start);
    return (await verify()).verification;
  }
  const ok=await policy();
  assert.equal(ok.rule,'finite-role-selector/1');
  assert.equal(ok.status,'proved-in-subset');
  assert.equal(ok.admissible,24);
  assert.equal(ok.domainSize,32);
  assert.equal(ok.selector.helper,'policy.select');
  report.steps.push('24/32 finite representatives');save();
  const desk=await open('desk');
  let pane=await v.window.showTextDocument(desk,{preview:false});
  async function show(name){
   const doc=await v.workspace.openTextDocument(path.join(dir,name+'.json'));
   await v.window.showTextDocument(doc,{preview:false});
   return v.commands.executeCommand('eidra.showReview');
  }
  const notes=()=>v.languages.getDiagnostics(desk.uri).filter(d=>d.source==='eidra-review');
  const normal=await show('normal');
  assert.ok(normal.some(x=>x.includes('policy.reconcile#ready":8')));
  assert.ok(normal.some(x=>x.includes('Baseline receipt on candidate: accepted')));
  report.steps.push('baseline admitted and exclusions');save();
  const wrong=await show('wrong');
  assert.ok(wrong.some(x=>x.includes('counterexample visited 6/32')));
  assert.ok(wrong.some(x=>x.includes('E2101 policy.reconcile#keep')));
  report.steps.push('E2101');save();
  const priv=await show('private');
  assert.ok(priv.includes('Selector helper changed true'));
  assert.ok(priv.includes('Baseline receipt on candidate: rejected'));
  const weak=await show('weakened');
  assert.ok(weak.some(x=>x.includes('policy contract edits')&&x.includes('reconcile ensures')));
  assert.ok(weak.includes('after policy.reconcile proved-in-subset 24/32'));
  assert.ok(weak.some(x=>x.includes('report(2, 501, 3, 4, true) => "1"')&&x.includes('冻结')));
  for(const engine of ['ref','vm'])assert.ok(weak.some(x=>x.includes(engine+' lockedBoxes failed observed "cartons_high" at desk:3 E3105')));
  for(let i=0;i<60&&notes().length!==4;i++)await new Promise(r=>setTimeout(r,100));
  assert.equal(notes().length,4);
  assert.ok(notes().every(d=>d.code==='E3105'&&d.range.start.line===2));
  report.steps.push('weak contract four mismatches at desk:3');save();
  pane=await v.window.showTextDocument(desk,{preview:false});
  assert.ok(await pane.edit(e=>e.insert(new v.Position(0,0),'// edit\n')));
  for(let i=0;i<60&&notes().length;i++)await new Promise(r=>setTimeout(r,100));
  assert.equal(notes().length,0);
  assert.ok((await show('weakened')).some(x=>x.includes('No unique open source')));
  report.steps.push('stale markers suppressed');
  await v.window.showTextDocument(desk,{preview:false});
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
