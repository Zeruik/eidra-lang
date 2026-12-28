'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'records.json'),JSON.stringify(report,null,2));
 try {
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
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
  async function jump(d,call,target){
   const pos=d.positionAt(d.getText().indexOf(call)+1);
   const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',d.uri,pos);
   assert.equal((defs[0].targetUri||defs[0].uri).toString(),target.uri.toString());
   assert.equal((defs[0].targetRange||defs[0].range).start.line,target.positionAt(target.getText().indexOf('fn '+call)).line);
   report.steps.push('jump '+call);save();
  }
  const reportDoc=await open('report');
  const ed=await v.window.showTextDocument(reportDoc);
  await wait(reportDoc,'E1601');
  const entry=await open('entry');
  await wait(entry,'E1601');
  const limits=await open('limits');
  const batch=await open('batch');
  await wait(entry,null);
  await wait(reportDoc,null);
  await jump(reportDoc,'decode',entry);
  await jump(reportDoc,'summarize',batch);
  const start=reportDoc.positionAt(reportDoc.getText().indexOf('item.change')+5);
  const hovers=await v.commands.executeCommand('vscode.executeHoverProvider',reportDoc.uri,start);
  assert.ok(hovers.some(h=>h.contents.some(c=>String(c.value||c).includes('change: IntResult'))));
  report.steps.push('hover change: IntResult');save();
  const replace=(len,s)=>ed.edit(e=>e.replace(new v.Range(start,start.translate(0,len)),s));
  assert.ok(await replace(6,''));
  await wait(reportDoc,'E1100');
  const items=await v.commands.executeCommand('vscode.executeCompletionItemProvider',reportDoc.uri,start);
  for(const [name,typ] of [['sku','Text'],['change','IntResult'],['line','Int']]){
    assert.ok(items.items.some(i=>i.label===name&&i.detail===typ&&i.kind===v.CompletionItemKind.Field));
    report.steps.push('after dot '+name);save();
  }
  assert.ok(await replace(0,'unknown'));
  await wait(reportDoc,'E1314');
  assert.ok(v.languages.getDiagnostics(reportDoc.uri).find(x=>x.code==='E1314').range.start.isEqual(start));
  assert.ok(await replace(7,'change'));
  await wait(reportDoc,null);
  await jump(reportDoc,'decode',entry);
  await v.commands.executeCommand('workbench.action.files.revert');
  const other=await v.window.showTextDocument(batch);
  const field=batch.positionAt(batch.getText().indexOf('item.sku')+5);
  const swap=s=>other.edit(e=>e.replace(new v.Range(field,field.translate(0,3)),s));
  assert.ok(await swap('bad'));
  await wait(batch,'E1314');await wait(reportDoc,'E1314');
  assert.ok(await swap('sku'));
  await wait(batch,null);await wait(reportDoc,null);
  await jump(reportDoc,'summarize',batch);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
