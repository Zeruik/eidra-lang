'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/studio');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'studio.json'),JSON.stringify(report,null,2));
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
  const budget=await open('budget');
  await v.window.showTextDocument(budget,{preview:false});
  await wait(budget,'E1601');
  const minutes=await open('minutes');
  const rates=await open('rates');
  await wait(budget,null);
  await jump(budget,'fee',rates);
  await jump(rates,'blocks',minutes);
  const sheet=await open('timesheet');
  await v.window.showTextDocument(sheet,{preview:false});
  await jump(sheet,'blocks',minutes);
  const editor=await v.window.showTextDocument(minutes,{preview:false});
  const change=async(a,b)=>{
   const i=minutes.getText().indexOf(a);assert.ok(i>=0);
   assert.ok(await editor.edit(e=>e.replace(new v.Range(minutes.positionAt(i),minutes.positionAt(i+a.length)),b)));
  };
  await change('edition 1;','edition 1; import rates;');
  await wait(budget,'E1600');await wait(sheet,'E1600');
  assert.ok(v.languages.getDiagnostics(sheet.uri).some(x=>x.message.includes('minutes -> rates -> minutes')));
  await change('edition 1; import rates;','edition 1;');
  await wait(budget,null);await wait(sheet,null);
  await jump(sheet,'blocks',minutes);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
