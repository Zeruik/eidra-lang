'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/nested');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'nested.json'),JSON.stringify(report,null,2));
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
  async function jump(d,call,target){
   const pos=d.positionAt(d.getText().indexOf(call)+1);
   const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',d.uri,pos);
   assert.equal((defs[0].targetUri||defs[0].uri).toString(),target.uri.toString());
   assert.equal((defs[0].targetRange||defs[0].range).start.line,target.positionAt(target.getText().indexOf('fn '+call)).line);
   report.steps.push('jump '+call);save();
  }
  const board=await open('board');
  const editor=await v.window.showTextDocument(board,{preview:false});
  await wait(board,'E1601');
  const route=await open('route'),clock=await open('clock');
  await wait(board,null);
  await jump(board,'trip',route);await jump(route,'stop(',clock);
  const at=board.getText().indexOf('.depart.name')+1;
  assert.ok(at>0);
  const hover=await v.commands.executeCommand('vscode.executeHoverProvider',board.uri,board.positionAt(at+1));
  assert.ok(hover.some(h=>h.contents.some(s=>s.value.includes('depart: Record(name:Text,time:IntResult)'))));
  report.steps.push('nested receiver hover');save();
  const start=board.positionAt(at+7);
  async function edit(a,b){
   assert.ok(await editor.edit(e=>e.replace(new v.Range(start,board.positionAt(at+7+a.length)),b)));
  }
  await edit('name','missing');
  await wait(board,'E1314');
  const err=v.languages.getDiagnostics(board.uri).find(d=>d.code==='E1314');
  assert.equal(board.getText(err.range),'missing');
  const items=(await v.commands.executeCommand('vscode.executeCompletionItemProvider',board.uri,start)).items;
  const labels=items.filter(x=>x.kind===v.CompletionItemKind.Field).map(x=>x.label);
  assert.ok(labels.includes('name')&&labels.includes('time')&&!labels.includes('duration')&&!labels.includes('depart'));
  report.steps.push('only inner fields suggested');save();
  await edit('missing','name');await wait(board,null);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,160);save();throw err}
};
