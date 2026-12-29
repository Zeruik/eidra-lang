'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/loom');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'loom.json'),JSON.stringify(report,null,2));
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
  const dispatch=await open('dispatch');
  await v.window.showTextDocument(dispatch,{preview:false});
  await wait(dispatch,'E1601');
  const trim=await open('trim'),cloth=await open('cloth'),bundles=await open('bundles');
  await wait(dispatch,null);
  const original=cloth.getText(),previous=bundles.getText();
  const next=name=>fs.readFileSync(path.join(dir,'next'+name+'.eidra'),'utf8');
  async function change(doc,text){
   const editor=await v.window.showTextDocument(doc,{preview:false});
   assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(0),doc.positionAt(doc.getText().length)),text)));
  }
  await change(cloth,next('cloth'));
  await wait(bundles,'E1301');await wait(dispatch,'E1301');
  await change(bundles,next('bundles'));
  await wait(bundles,null);await wait(dispatch,null);
  await jump(bundles,'cut',cloth);await jump(cloth,'usable',trim);
  await change(cloth,original);
  await wait(bundles,'E1314');await wait(dispatch,'E1314');
  await change(bundles,previous);
  await wait(bundles,null);await wait(dispatch,null);
  await jump(dispatch,'pairs',bundles);
  for(const doc of [cloth,bundles]){
   await v.window.showTextDocument(doc,{preview:false});
   await v.commands.executeCommand('workbench.action.files.revert');
  }
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
