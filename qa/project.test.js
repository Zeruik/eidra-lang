'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'project.json'),JSON.stringify(report,null,2));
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
  const quote=await open('quote');
  await v.window.showTextDocument(quote,{preview:false});
  await wait(quote,'E1601');
  const trays=await open('trays');
  const menu=await open('menu');
  await wait(quote,null);
  await jump(quote,'order',menu);
  await jump(menu,'count',trays);
  const packing=await open('packing');
  const ed=await v.window.showTextDocument(packing,{preview:false});
  await jump(packing,'count',trays);
  async function replace(doc,from,to){
   const editor=await v.window.showTextDocument(doc,{preview:false});
   const i=doc.getText().indexOf(from);assert.ok(i>=0);
   assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(i),doc.positionAt(i+from.length)),to)));
  }
  await replace(packing,'count(jobs','roundUp(jobs');
  await wait(packing,'E1603');
  await replace(packing,'roundUp(jobs','count(jobs');
  await wait(packing,null);
  await replace(trays,'expose count','expose roundUp');
  await wait(packing,'E1603');
  await wait(quote,'E1603');
  await replace(trays,'expose roundUp','expose count');
  await wait(packing,null);await wait(quote,null);
  await jump(packing,'count',trays);
  for(const doc of [packing,trays]){
   await v.window.showTextDocument(doc);
   await v.commands.executeCommand('workbench.action.files.revert');
  }
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
