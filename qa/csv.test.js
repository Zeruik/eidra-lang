'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/csv');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'csv.json'),JSON.stringify(report,null,2));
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
  const doc=await open('register');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  const exhibit=await open('exhibit');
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
  await inspect('parse, rows',8,doc,'rows','rows: List<Text>');
  await inspect('exhibit.parse',9,exhibit,'parse','Result<Record(');
  const hints=await v.commands.executeCommand('vscode.executeCompletionItemProvider',doc.uri,doc.positionAt(original.indexOf('csvRows')));
  for(const name of ['csvRows','csvFields','csvLine','csvIssue'])assert.ok(hints.items.some(i=>i.label===name),name);
  report.steps.push('CSV completions');save();
  async function bad(source,change,code,span){
    const at=original.indexOf(source);
    assert.ok(at>=0);
    const replace=async(a,b)=>assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(at),doc.positionAt(at+a.length)),b)));
    await replace(source,change);await wait(doc,code);
    const d=v.languages.getDiagnostics(doc.uri).find(x=>x.code===code);
    assert.equal(doc.getText(d.range),span);
    await replace(change,source);await wait(doc,null);
  }
  await bad('csvRows(source)','csvRows(7)','E1301','7');
  await bad('csvRows(source)','csvIssue(source)','E1327','csvIssue(source)');
  await bad('exhibit.parse','load','E1328','load');
  await inspect('exhibit.parse',9,exhibit,'parse','Result<Record(');
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
