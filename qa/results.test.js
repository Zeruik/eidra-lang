'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'results.json'),JSON.stringify(report,null,2));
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
  const ledger=await open('ledger');
  await v.window.showTextDocument(ledger);
  await wait(ledger,'E1601');
  const row=await open('row');
  await wait(row,'E1601');
  const limits=await open('limits');
  await wait(row,null);
  await wait(ledger,null);
  await jump(ledger,'adjustment',row);
  await jump(row,'within',limits);
  const ed=await v.window.showTextDocument(row);
  const start=row.positionAt(row.getText().indexOf('okInt(delta)')+6);
  const items=await v.commands.executeCommand('vscode.executeCompletionItemProvider',row.uri,start);
  for (const name of ['IntResult','readInt','okInt','errInt','valueOr','isOk','errorCode']) {
    assert.ok(items.items.some(i=>i.label===name));
    report.steps.push('complete '+name);
  }
  const replace=(len,s)=>ed.edit(e=>e.replace(new v.Range(start,start.translate(0,len)),s));
  assert.ok(await replace(5,'parsed'));
  await wait(row,'E1312');
  await wait(ledger,'E1312');
  const bad=v.languages.getDiagnostics(row.uri).find(x=>x.code==='E1312');
  assert.ok(bad.range.start.isEqual(start));
  assert.ok(await replace(6,'delta'));
  await wait(row,null);
  await wait(ledger,null);
  await jump(ledger,'adjustment',row);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
