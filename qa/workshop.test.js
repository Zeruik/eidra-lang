'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/workshop');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'workshop.json'),JSON.stringify(report,null,2));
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
  const doc=await open('checkout');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  const table=await open('table');
  const rules=await open('rules');
  const ledger=await open('ledger');
  const shipment=await open('shipment');
  await wait(doc,null);
  async function jump(from,word,to,decl){
    const at=from.getText().indexOf(word);
    assert.ok(at>=0);
    const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',from.uri,from.positionAt(at+word.indexOf('.')+2));
    assert.ok(defs.length,word);
    const d=defs[0];
    assert.equal((d.targetUri||d.uri).toString(),to.uri.toString());
    assert.equal(to.getText(d.targetSelectionRange||d.range),decl);
    report.steps.push(word);save();
  }
  await jump(doc,'ledger.audit',ledger,'audit');
  const exe=path.join(dir,'bin',process.platform==='win32'?'eidra.exe':'eidra');
  async function present(name,count){
    const expected=fs.readFileSync(path.join(dir,name+'.txt'),'utf8').replace(/\r\n/g,'\n');
    for(const engine of ['vm','ref']){
      const raw=require('node:child_process').execFileSync(exe,['run','checkout.eidra','--project','checkout.eidrap','--engine',engine,'--json'],{cwd:dir,timeout:20000,windowsHide:true});
      const data=JSON.parse(raw.toString()).data;
      assert.equal(data.engine,engine);assert.equal(data.output,expected);assert.equal(data.value,count);
      if(engine==='vm'){
        const view=await v.workspace.openTextDocument({language:'plaintext',content:data.output});
        await v.window.showTextDocument(view,{preview:false});
        assert.equal(v.window.activeTextEditor.document.getText().replace(/\r\n/g,'\n'),expected);
        await v.commands.executeCommand('workbench.action.revertAndCloseActiveEditor');
      }
    }
    report.steps.push({name,count,output:expected});save();
  }
  await present('pending',8);
  const ed=await v.window.showTextDocument(doc,{preview:false});
  async function change(before,after){
    const index=doc.getText().indexOf(before);
    assert.ok(index>=0);
    assert.ok(await ed.edit(e=>e.replace(new v.Range(doc.positionAt(index),doc.positionAt(index+before.length)),after)));
  }
  await change('shipment.pending()','7');
  await wait(doc,'E1301');
  const fault=v.languages.getDiagnostics(doc.uri).find(d=>d.code==='E1301');
  assert.equal(doc.getText(fault.range),'source');
  await change('let source = 7','let source = shipment.repaired()');
  await wait(doc,null);await jump(doc,'shipment.repaired',shipment,'repaired');
  assert.ok(await doc.save());
  await present('repaired',0);
  const le=await v.window.showTextDocument(ledger,{preview:false});
  const pos=ledger.positionAt(ledger.getText().indexOf('fn audit')+3);
  le.selection=new v.Selection(pos,pos);
  const result=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(result.verification.status,'proof_unknown');
  report.steps.push(result.verification.status);save();
  const carton=await open('carton');
  const old=await open('manifest');
  await v.window.showTextDocument(old,{preview:false});
  await jump(old,'carton.decode',carton,'decode');await wait(old,null);
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
