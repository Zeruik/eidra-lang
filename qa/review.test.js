'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/review');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'review.json'),JSON.stringify(report,null,2));
 try {
  const start=Date.now();
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
  report.activationMs=Date.now()-start;save();
  const open=name=>v.workspace.openTextDocument(path.join(dir,name+'.eidra'));
  const src=await open('dispatch');
  let editor=await v.window.showTextDocument(src,{preview:false});
  const doc=await v.workspace.openTextDocument(path.join(dir,'failed.json'));
  const show=async()=>{
   await v.window.showTextDocument(doc,{preview:false});
   return v.commands.executeCommand('eidra.showReview');
  };
  const notes=()=>v.languages.getDiagnostics(src.uri).filter(d=>d.source==='eidra-review');
  const lines=await show();
  assert.ok(lines.some(l=>l.includes('after cloth.count proved-in-subset 101/101')));
  assert.ok(lines.some(l=>l.includes('E2101 batch#exact')));
  assert.ok(lines.some(l=>l.includes('Baseline receipt on candidate: rejected')));
  for(let i=0;i<60&&notes().length<2;i++)await new Promise(r=>setTimeout(r,100));
  assert.equal(notes().length,2);
  assert.ok(notes().every(d=>d.range.start.line===5&&d.code==='E2101'));
  report.steps.push('finite 101/101','ref + vm batch#exact line 6');save();
  editor=await v.window.showTextDocument(src,{preview:false});
  assert.ok(await editor.edit(e=>e.insert(new v.Position(0,0),'// unsaved\n')));
  for(let i=0;i<60&&notes().length;i++)await new Promise(r=>setTimeout(r,100));
  assert.equal(notes().length,0);
  assert.ok((await show()).some(l=>l.includes('No unique open source')));
  assert.equal(notes().length,0);
  report.steps.push('cleared','digest mismatch skipped');
  editor=await v.window.showTextDocument(src,{preview:false});
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,160);save();throw err}
};
