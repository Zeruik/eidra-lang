'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/aliases');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'aliases.json'),JSON.stringify(report,null,2));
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
  const catalog=await open('catalog');
  const editor=await v.window.showTextDocument(catalog,{preview:false});
  await wait(catalog,'E1601');
  const sizes=await open('sizes'),art=await open('artwork'),mount=await open('mount');
  await wait(catalog,null);
  async function inspect(name,target){
   const pos=catalog.positionAt(catalog.getText().indexOf(name)+name.indexOf('.')+2);
   const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',catalog.uri,pos);
   const dest=defs[0].targetUri||defs[0].uri;
   assert.equal(dest.toString(),target.uri.toString());
   const hover=await v.commands.executeCommand('vscode.executeHoverProvider',catalog.uri,pos);
   assert.ok(hover.some(h=>h.contents.some(s=>s.value.includes('type '+name+' = Record('))));
   report.steps.push('definition and hover '+name);save();
  }
  await inspect('mount.Item',mount);
  await inspect('artwork.Item',art);
  const symbols=await v.commands.executeCommand('vscode.executeDocumentSymbolProvider',mount.uri);
  assert.ok(symbols.some(s=>s.name==='mount.Batch'));
  const at=catalog.getText().indexOf('mount.Item')+6;
  const point=catalog.positionAt(at);
  const change=async(a,b)=>{
   assert.ok(await editor.edit(e=>e.replace(new v.Range(point,catalog.positionAt(at+a.length)),b)));
  };
  await change('Item','Margin');await wait(catalog,'E1212');
  const err=v.languages.getDiagnostics(catalog.uri).find(d=>d.code==='E1212');
  assert.equal(catalog.getText(err.range),'Margin');
  await change('Margin','');await wait(catalog,'E1100');
  const result=await v.commands.executeCommand('vscode.executeCompletionItemProvider',catalog.uri,point);
  const names=result.items.filter(x=>x.kind===v.CompletionItemKind.TypeParameter).map(x=>x.label).sort();
  assert.deepEqual(names,['Batch','Item']);
  report.steps.push('public aliases only');save();
  await change('','Item');await wait(catalog,null);
  await inspect('mount.Item',mount);
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
