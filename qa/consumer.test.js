'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'consumer.json'),JSON.stringify(report,null,2));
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
  const owner=await open('routing');
  await v.window.showTextDocument(owner,{preview:false});
  await wait(owner,'E1601');
  const leaf=await open('deposit');
  await wait(owner,null);
  await jump(owner,'refund',leaf);
  const verify=async code=>{
   const ed=await v.window.showTextDocument(owner,{preview:false});
   const pos=owner.positionAt(owner.getText().indexOf('fn review')+3);
   ed.selection=new v.Selection(pos,pos);
   const r=await v.commands.executeCommand('eidra.verifyAtCursor');
   await wait(owner,code);
   assert.equal(r.units.length,2);
   return r.verification;
  };
  const change=async(doc,before,after)=>{
   const ed=await v.window.showTextDocument(doc,{preview:false});
   const i=doc.getText().indexOf(before);
   assert.ok(i>=0);
   assert.ok(await ed.edit(e=>e.replace(new v.Range(doc.positionAt(i),doc.positionAt(i+before.length)),after)));
   await wait(owner,'W4102');
  };
  const rule='finite-consumer/1';
  const first=await verify(rule);
  assert.equal(first.admissible,2688);
  assert.equal(first.domainSize,2772);
  assert.equal(first.dependency.function,'deposit.refund');
  report.receipt=first.receiptSha256;
  await change(leaf,'cups * 25','cups * 24');
  const unknown=await verify('E4000');
  assert.equal(unknown.status,'proof_unknown');
  assert.equal(unknown.visited,0);
  await change(leaf,'cups * 24','cups * 25');
  assert.equal((await verify(rule)).receiptSha256,first.receiptSha256);
  await change(owner,'cents >= 250','cents > 250');
  const wrong=await verify('E2101');
  assert.equal(wrong.counterexample.call,'routing.review(10, 0, false, true)');
  report.steps.push(wrong.counterexample.call);
  await change(owner,'cents > 250','cents >= 250');
  assert.equal((await verify(rule)).receiptSha256,first.receiptSha256);
  for (const d of [leaf,owner]) {
   await v.window.showTextDocument(d);
   await v.commands.executeCommand('workbench.action.files.revert');
  }
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
