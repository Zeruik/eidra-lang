'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/stockhost');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'stockhost.json'),JSON.stringify(report,null,2));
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

  const doc=await open('balance');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  const lib=await open('readings');
  for(const name of ['shelf','booked','damage']) await open(name);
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

  for(const name of ['shelf','booked','damage'])
    await inspect('readings.current('+name,10,lib,'current','T = '+name+'.Count');
  const wrong='damage.checked(reserved)',right='booked.checked(reserved)';
  const at=original.indexOf(right);
  async function edit(from,to){
    assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(at),doc.positionAt(at+from.length)),to)));
  }
  await edit(right,wrong);
  await wait(doc,'E1301');
  const issue=v.languages.getDiagnostics(doc.uri).find(x=>x.code==='E1301');
  assert.equal(doc.getText(issue.range),wrong);
  assert.ok(issue.message.includes('booked.Count')&&issue.message.includes('damage.Count'));
  await edit(wrong,right);
  await wait(doc,null);
  await inspect('readings.current(booked',10,lib,'current','T = booked.Count');
  const pos=doc.positionAt(original.indexOf('fn free')+3);
  editor.selection=new v.Selection(pos,pos);
  const proof=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(proof.verification.status,'proof_unknown');
  report.steps.push('free proof_unknown');save();
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
