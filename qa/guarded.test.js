'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'guarded.json'),JSON.stringify(report,null,2));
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
  const bill=await open('invoice');
  await v.window.showTextDocument(bill,{preview:false});
  await wait(bill,'E1601');
  const ship=await open('dispatch');
  await v.window.showTextDocument(ship,{preview:false});
  const tariff=await open('tariff');
  await wait(bill,null);await wait(ship,null);
  await jump(bill,'price',tariff);
  const rule='finite-guarded/1';
  async function verify(doc,code=rule){
   const ed=await v.window.showTextDocument(doc,{preview:false});
   const pos=doc.positionAt(doc.getText().indexOf('fn ')+3);
   ed.selection=new v.Selection(pos,pos);
   const r=await v.commands.executeCommand('eidra.verifyAtCursor');
   await wait(doc,code);
   assert.equal(r.units.length,2);
   return r.verification;
  }
  async function edit(doc,from,to){
   const ed=await v.window.showTextDocument(doc,{preview:false});
   const i=doc.getText().indexOf(from);assert.ok(i>=0);
   assert.ok(await ed.edit(e=>e.replace(new v.Range(doc.positionAt(i),doc.positionAt(i+from.length)),to)));
  }
  const a=await verify(bill),b=await verify(ship);
  assert.equal(a.coverage.excluded,4);
  assert.equal(a.coverage.bypassed,28);
  assert.equal(b.coverage.called,24);
  assert.ok(v.languages.getDiagnostics(bill.uri).some(x=>x.message.includes('28 early returns')));
  report.coverage=[a.coverage,b.coverage];
  assert.equal(a.admissible,52);assert.equal(b.admissible,26);
  await edit(tariff,'return okInt(pages * 8)','return okInt(pages * 7)');
  for(const doc of [bill,ship]){
   await wait(doc,'W4102');
   assert.equal((await verify(doc,'E4000')).status,'proof_unknown');
  }
  await edit(tariff,'return okInt(pages * 7)','return okInt(pages * 8)');
  assert.equal((await verify(ship)).receiptSha256,b.receiptSha256);
  assert.equal((await verify(bill)).receiptSha256,a.receiptSha256);
  await edit(bill,'if proof || pages == 0','if proof');
  const bad=await verify(bill,'E2101');
  assert.equal(bad.counterexample.call,'invoice.charge(0, false, false)');
  report.steps.push(bad.counterexample.call);
  await wait(ship,rule);
  await edit(bill,'if proof {','if proof || pages == 0 {');
  assert.equal((await verify(bill)).receiptSha256,a.receiptSha256);
  for(const doc of [bill,tariff]){
   await v.window.showTextDocument(doc);
   await v.commands.executeCommand('workbench.action.files.revert');
  }
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
