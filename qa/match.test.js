'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'match.json'),JSON.stringify(report,null,2));
 try {
  const start=Date.now();
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
  report.activationMs=Date.now()-start;save();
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
  const doc=await open('invoice');
  const ed=await v.window.showTextDocument(doc);
  await wait(doc,'E1601');
  const billing=await open('billing');
  await wait(billing,'E1601');
  const policy=await open('policy');
  await open('ledger');
  await wait(billing,null);await wait(doc,null);
  await jump(doc,'decode',billing);
  await jump(billing,'charge',policy);
  async function payload(use,binder,detail){
   const pos=doc.positionAt(doc.getText().indexOf(use));
   const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',doc.uri,pos);
   const range=defs[0].targetRange||defs[0].range;
   assert.ok(range.start.isEqual(doc.positionAt(doc.getText().indexOf(binder)+binder.indexOf('(')+1)));
   const h=await v.commands.executeCommand('vscode.executeHoverProvider',doc.uri,pos);
   assert.ok(h.some(x=>x.contents.some(c=>String(c.value||c).includes(detail))));
   report.steps.push(detail);save();
  }
  await payload('x == "qty_syntax"','.err(x) -> x','x: Text');
  await payload('x == 0','.ok(x) -> x','x: Int');
  async function replace(before,after,code){
   const at=doc.getText().indexOf(before);
   assert.ok(at>=0);
   assert.ok(await ed.edit(e=>e.replace(new v.Range(doc.positionAt(at),doc.positionAt(at+before.length)),after)));
   await wait(doc,code);
  }
  await replace('.err(reason) -> reject','.ok(reason) -> reject','E1112');
  await replace('.ok(reason) -> reject','.err(reason) -> reject',null);
  await replace('reject(row.line, reason)','reason','E1321');
  await replace('-> reason);','-> reject(row.line, reason));',null);
  await replace('reject(row.line, reason)','reject(row.line, amount)','E1205');
  await replace('reject(row.line, amount)','reject(row.line, reason)',null);
  await jump(doc,'decode',billing);
  await v.commands.executeCommand('workbench.action.files.revert');
  const policyEditor=await v.window.showTextDocument(policy);
  async function verify(name){
   const pos=policy.positionAt(policy.getText().indexOf('fn '+name)+3);
   policyEditor.selection=new v.Selection(pos,pos);
   return (await v.commands.executeCommand('eidra.verifyAtCursor')).verification;
  }
  const unsupported=await verify('charge');
  assert.equal(unsupported.status,'proof_unknown');
  assert.equal(unsupported.visited,0);
  assert.equal(policy.getText(policyEditor.selection),'units');
  report.steps.push('charge unknown at unbounded units');save();
  const bounded=await verify('allowed');
  assert.equal(bounded.status,'proved-in-subset');
  assert.equal(bounded.admissible,111);
  report.steps.push('allowed 111 inputs');save();
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
