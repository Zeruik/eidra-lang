'use strict';
const v=require('vscode'),path=require('path'),fs=require('fs'),assert=require('node:assert/strict');
exports.run=async()=>{
 const dir=path.resolve(__dirname,'../.local/host');
 const report={version:v.version,steps:[]};
 const save=()=>fs.writeFileSync(path.join(dir,'result.json'),JSON.stringify(report,null,2));
 try{
  assert.equal((await v.extensions.getExtension('TechABJ.eidra-lang').activate()).ready,true);
  const d=await v.workspace.openTextDocument(path.join(dir,'sample.eidra'));
  const e=await v.window.showTextDocument(d);
  const pos=d.positionAt(d.getText().lastIndexOf('vacant'));
  const verify=()=>v.commands.executeCommand('eidra.verifyAtCursor');
  async function expect(code){
   for(let i=0;i<100;i++){
    if(v.languages.getDiagnostics(d.uri).some(x=>x.source==='eidra' && x.code===code)){
      report.steps.push(code);save();return;
    }
    await new Promise(r=>setTimeout(r,80));
   }
   throw Error('Missing '+code);
  }
  const defs=await v.commands.executeCommand('vscode.executeDefinitionProvider',d.uri,pos);
  assert.equal((defs[0].range||defs[0].targetRange).start.line,2);
  report.steps.push('definition');
  e.selection=new v.Selection(pos,pos);
  const failed=await verify();
  assert.equal(failed.verification.counterexample.call,'vacant(6)');
  await expect('E2101');
  assert.equal(e.selection.start.line,3);
  const fix=d.positionAt(d.getText().indexOf('return 1')+7);
  assert.ok(await e.edit(b=>b.replace(new v.Range(fix,fix.translate(0,1)),'0')));
  await expect('W4102');
  e.selection=new v.Selection(pos,pos);
  const pass=await verify();
  assert.equal(pass.verification.admissible,7);
  await expect('finite-int-bool/1');
  assert.ok(await e.edit(b=>b.insert(d.positionAt(d.getText().length),'\n// edited')));
  await expect('W4102');
  await v.commands.executeCommand('workbench.action.files.revert');
  report.success=true;save();
 }catch(err){report.error=err.message.slice(0,180);save();throw err}
};
