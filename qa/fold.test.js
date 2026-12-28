'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'fold.json'),JSON.stringify(report,null,2));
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
  const stock=await open('stock');
  const ed=await v.window.showTextDocument(stock);
  await wait(stock,'E1601');
  const entry=await open('entry');
  await wait(entry,'E1601');
  await open('limits');
  const totals=await open('totals');
  await wait(entry,null);await wait(stock,null);
  await jump(stock,'begin',totals);
  await jump(stock,'add',totals);
  const start=stock.positionAt(stock.getText().indexOf('foldBy(.sku')+8);
  const hovers=await v.commands.executeCommand('vscode.executeHoverProvider',stock.uri,start);
  assert.ok(hovers.some(h=>h.contents.some(c=>String(c.value||c).includes('sku: Text'))));
  report.steps.push('key hover');save();
  const replace=(n,s)=>ed.edit(e=>e.replace(new v.Range(start,start.translate(0,n)),s));
  assert.ok(await replace(3,''));
  await wait(stock,'E1100');
  const items=await v.commands.executeCommand('vscode.executeCompletionItemProvider',stock.uri,start);
  const fields=items.items.filter(i=>i.kind===v.CompletionItemKind.Field).map(i=>i.label).sort();
  assert.deepEqual(fields,['line','sku']);
  report.steps.push('scalar keys only');save();
  assert.ok(await replace(0,'change'));
  await wait(stock,'E1315');
  assert.ok(v.languages.getDiagnostics(stock.uri).find(x=>x.code==='E1315').range.start.isEqual(start));
  assert.ok(await replace(6,'sku'));
  await wait(stock,null);
  await v.commands.executeCommand('workbench.action.files.revert');
  const other=await v.window.showTextDocument(totals);
  const pos=totals.positionAt(totals.getText().indexOf('fn add'));
  const swap=(n,s)=>other.edit(e=>e.replace(new v.Range(pos,pos.translate(0,n)),s));
  assert.ok(await swap(2,'task'));
  await wait(stock,'E1401');
  assert.ok(await swap(4,'fn'));
  await wait(stock,null);await jump(stock,'add',totals);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
