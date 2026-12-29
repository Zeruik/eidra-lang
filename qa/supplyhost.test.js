'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/supplyhost');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'supplyhost.json'),JSON.stringify(report,null,2));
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
  const doc=await open('supply');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  await open('amounts');await open('quantities');const ledger=await open('ledger'),billing=await open('billing');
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
  await inspect('ledger.replenish',9,ledger,'replenish','quantities.OnHand');
  await inspect('billing.invoice',10,billing,'invoice','IntResult');
  await inspect('stock = counted',9,doc,'counted','quantities.OnHand');
  async function bad(source,change,code,span){
    const at=original.indexOf(source);
    assert.ok(at>=0);
    const replace=async(a,b)=>assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(at),doc.positionAt(at+a.length)),b)));
    await replace(source,change);await wait(doc,code);
    const d=v.languages.getDiagnostics(doc.uri).find(x=>x.code===code);
    assert.equal(doc.getText(d.range),span);
    if(code==='E1301') assert.ok(d.message.includes('expected quantities.OnHand, found amounts.Credit'));
    await replace(change,source);await wait(doc,null);
  }
  await bad('stock = counted','stock = amounts.voucher(1)','E1301','amounts.voucher(1)');
  await inspect('ledger.replenish',9,ledger,'replenish','quantities.Reserved');
  const pos=doc.positionAt(original.indexOf('fn purchase')+3);
  editor.selection=new v.Selection(pos,pos);
  const proof=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(proof.verification.status,'proof_unknown');
  report.steps.push('purchase proof_unknown');save();
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
