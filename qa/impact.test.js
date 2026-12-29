'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/impact');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'impact.json'),JSON.stringify(report,null,2));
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
  const labels=await open('labels');
  await v.window.showTextDocument(labels,{preview:false});
  await wait(labels,'E1601');
  const lib=await open('cartons');
  const padding=await open('padding');
  await wait(labels,null);
  await jump(labels,'boxes',lib);
  await jump(padding,'boxes',lib);
  const editor=await v.window.showTextDocument(lib,{preview:false});
  const change=async(a,b)=>{
   const i=lib.getText().indexOf(a);assert.ok(i>=0);
   assert.ok(await editor.edit(e=>e.replace(new v.Range(lib.positionAt(i),lib.positionAt(i+a.length)),b)));
  };
  await change('fn boxes','task boxes');
  for(const doc of [labels,padding]){
   await wait(doc,'E1401');
   assert.ok(v.languages.getDiagnostics(doc.uri).some(x=>x.message.includes('Keep the calculation pure')));
  }
  await change('task boxes','fn boxes');
  await wait(labels,null);await wait(padding,null);
  await change('1..60','1..90');
  const pos=labels.positionAt(labels.getText().indexOf('boxes')+1);
  for(let i=0;i<60;i++){
   const h=await v.commands.executeCommand('vscode.executeHoverProvider',labels.uri,pos);
   report.hover=h.flatMap(x=>x.contents.map(c=>c.value||c));if(JSON.stringify(report.hover).includes('1..90')){report.steps.push('hover 1..90');break;}
   await new Promise(r=>setTimeout(r,150));
  }
  assert.ok(report.steps.includes('hover 1..90'));
  await jump(labels,'boxes',lib);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
