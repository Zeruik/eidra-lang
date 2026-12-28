'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'collect.json'),JSON.stringify(report,null,2));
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
  const doc=await open('monitor');
  await v.window.showTextDocument(doc);
  await wait(doc,'E1601');
  const sample=await open('sample');
  await wait(sample,'E1601');
  await open('policy');
  const stats=await open('stats');
  await wait(sample,null);await wait(doc,null);
  await jump(doc,'decode',sample);
  await jump(doc,'retain',sample);
  await jump(doc,'positive',sample);
  await jump(doc,'update',stats);
  const ed=await v.window.showTextDocument(sample);
  async function swap(before,after,code){
   const offset=sample.getText().indexOf(before);
   assert.ok(offset>=0);
   assert.ok(await ed.edit(e=>e.replace(new v.Range(sample.positionAt(offset),sample.positionAt(offset+before.length)),after)));
   await wait(doc,code);
   if(code){
    const target=doc.positionAt(doc.getText().indexOf(code==='E1401'?'decode':'positive'));
    assert.ok(v.languages.getDiagnostics(doc.uri).some(x=>x.code===code&&x.range.start.isEqual(target)));
   }
  }
  await swap('fn decode','task decode','E1401');
  await swap('task decode','fn decode',null);
  await swap('fn positive(position: Int','fn positive(position: Text','E1319');
  await swap('fn positive(position: Text','fn positive(position: Int',null);
  await jump(doc,'retain',sample);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,150);save();throw err}
};
