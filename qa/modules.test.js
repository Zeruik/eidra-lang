'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'modules.json'),JSON.stringify(report,null,2));
 try {
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
  const open=name=>v.workspace.openTextDocument(path.join(dir,name+'.eidra'));
  const plan=await open('plan');
  await v.window.showTextDocument(plan);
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
  await wait(plan,'E1601');
  const stock=await open('stock');
  await wait(stock,'E1601');
  const packing=await open('packing');
  await wait(plan,null); await wait(stock,null);
  async function jump(d,call,target){
   const pos=d.positionAt(d.getText().indexOf(call)+1);
   const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',d.uri,pos);
   assert.equal((defs[0].targetUri||defs[0].uri).toString(),target.uri.toString());
   assert.equal((defs[0].targetRange||defs[0].range).start.line,target.positionAt(target.getText().indexOf('fn '+call)).line);
   report.steps.push('jump '+call);save();
  }
  await jump(plan,'order',stock);
  await jump(stock,'cartons',packing);
  const ed=await v.window.showTextDocument(packing);
  const start=packing.positionAt(packing.getText().indexOf('cartons'));
  async function rename(a,b){
    assert.ok(await ed.edit(edit=>edit.replace(new v.Range(start,start.translate(0,a.length)),b)));
  }
  await rename('cartons','packs');
  await wait(stock,'E1207');await wait(plan,'E1207');
  await rename('packs','cartons');
  await wait(stock,null);await wait(plan,null);
  await jump(plan,'order',stock);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
