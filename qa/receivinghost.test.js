'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/receivinghost');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'receivinghost.json'),JSON.stringify(report,null,2));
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
  async function edit(from,to){
    const idx=lib.getText().indexOf(from);
    assert.ok(idx>=0);
    assert.ok(await ed.edit(e=>e.replace(new v.Range(lib.positionAt(idx),lib.positionAt(idx+from.length)),to)));
  }
  await edit('return newer;','return older;');
  await wait(doc,'W4102');
  await wait(lib,'W4102');
  const bad=await policy();
  assert.equal(bad.status,'counterexample');
  assert.equal(bad.counterexample.call,'policy.reconcile(ok(0), ok(1), false)');
  await wait(lib,'E2101');
  const issue=v.languages.getDiagnostics(lib.uri).find(x=>x.code==='E2101');
  assert.ok(lib.getText(issue.range).includes('revise'));
  report.steps.push(bad.counterexample.call);save();
  await edit('return older;','return newer;');
  await wait(lib,'W4102');
  const restored=await policy();
  assert.equal(restored.receiptSha256,ok.receiptSha256);
  report.steps.push('receipt reproduced');save();
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
