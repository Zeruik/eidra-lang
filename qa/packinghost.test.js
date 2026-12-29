'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/packinghost');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'packinghost.json'),JSON.stringify(report,null,2));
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

  const doc=await open('plan');
  const editor=await v.window.showTextDocument(doc,{preview:false});
  await wait(doc,'E1601');
  const lib=await open('revision');
  for(const name of ['trays','labels']) await open(name);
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

  for(const name of ['trays','labels'])
    await inspect('revision.replace(gather(-> '+name,10,lib,'replace','T = '+name+'.Count] ensures exact');
  const wrong='gather(-> labels.read, after)',right='gather(-> trays.read, after)';
  const at=original.indexOf(right);
  async function edit(from,to){
    assert.ok(await editor.edit(e=>e.replace(new v.Range(doc.positionAt(at),doc.positionAt(at+from.length)),to)));
  }
  await edit(right,wrong);
  await wait(doc,'E1301');
  const issue=v.languages.getDiagnostics(doc.uri).find(x=>x.code==='E1301');
  assert.equal(doc.getText(issue.range),wrong);
  assert.ok(issue.message.includes('trays.Count')&&issue.message.includes('labels.Count'));
  await edit(wrong,right);
  await wait(doc,null);
  await inspect('revision.finalSlot(bins)',10,lib,'finalSlot','T = trays.Count] ensures last');
  const pos=doc.positionAt(original.indexOf('fn surplus')+3);
  editor.selection=new v.Selection(pos,pos);
  const proof=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(proof.verification.status,'proof_unknown');
  report.steps.push('surplus proof_unknown');save();
  await v.commands.executeCommand('workbench.action.files.revert');
  const ed=await v.window.showTextDocument(lib,{preview:false});
  const body=lib.getText(),start=body.indexOf('fn replace')+3;
  ed.selection=new v.Selection(lib.positionAt(start),lib.positionAt(start));
  const outcome=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(outcome.verification.status,'proof_unknown');
  report.steps.push('replace proof_unknown');save();
  const idx=body.indexOf('return fresh;');
  const insert='assert leak: old == fresh; ';
  assert.ok(await ed.edit(e=>e.insert(lib.positionAt(idx),insert)));
  await wait(lib,'E1307');
  const err=v.languages.getDiagnostics(lib.uri).find(x=>x.code==='E1307');
  assert.equal(lib.getText(err.range),'old == fresh');
  assert.ok(await ed.edit(e=>e.delete(new v.Range(lib.positionAt(idx),lib.positionAt(idx+insert.length)))));
  assert.equal(lib.getText(),body);
  // Repair removes the type error. Both earlier checks remain stale.
  await wait(lib,'W4102');
  await wait(doc,'W4102');
  for(let i=0;i<150;i++){
    if (![lib,doc].some(d=>v.languages.getDiagnostics(d.uri).some(x=>x.source==='eidra' && x.severity===v.DiagnosticSeverity.Error))) break;
    await new Promise(r=>setTimeout(r,100));
  }
  for(const d of [lib,doc]) assert.ok(!v.languages.getDiagnostics(d.uri).some(x=>x.source==='eidra' && x.severity===v.DiagnosticSeverity.Error));
  ed.selection=new v.Selection(lib.positionAt(start),lib.positionAt(start));
  const fresh=await v.commands.executeCommand('eidra.verifyAtCursor');
  assert.equal(fresh.verification.status,'proof_unknown');
  for(let i=0;i<100 && v.languages.getDiagnostics(lib.uri).some(x=>x.code==='W4102');i++)
    await new Promise(r=>setTimeout(r,50));
  assert.ok(!v.languages.getDiagnostics(lib.uri).some(x=>x.code==='W4102'));
  report.steps.push('repaired, verified again, still unknown');save();
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
