'use strict';
// Entry for VS Code --extensionTestsPath. Exercise the editor's real providers.
const assert = require('node:assert/strict');
const path = require('node:path');
const fs = require('node:fs');
const vscode = require('vscode');

async function until(predicate, what) {
    const end = Date.now() + 12000;
    while (Date.now() < end) {
        const r = predicate();
        if (r) return r;
        await new Promise(resolve => setTimeout(resolve, 125));
    }
    throw new Error('Timed out awaiting ' + what);
}

async function run() {
    const root = path.resolve(__dirname, '..', '.local', 'ide');
    const report = { version: vscode.version, trusted: vscode.workspace.isTrusted, checks: [] };
    const save = () => fs.writeFileSync(path.join(root, 'result.json'), JSON.stringify(report, null, 2));
    save();
    try {
        const extension = vscode.extensions.getExtension('TechABJ.eidra-lang');
        assert.ok(extension, 'extension available');
        const api = await extension.activate();
        assert.equal(api?.ready, true, 'trusted local server running');
        report.checks.push('activation');
        const filename = path.join(root, 'sample.eidra');
        const doc = await vscode.workspace.openTextDocument(filename);
        assert.equal(doc.languageId, 'eidra');
        const editor = await vscode.window.showTextDocument(doc);
        const diagnostics = () => vscode.languages.getDiagnostics(doc.uri).filter(x => x.source === 'eidra');
        await until(() => diagnostics().some(x => x.code === 'E1301'), 'initial diagnostic');
        report.checks.push('diagnostics');
        const pos = doc.positionAt(doc.getText().indexOf('twice("3")'));
        const fix = doc.positionAt(doc.getText().indexOf('"3"'));
        assert.ok(await editor.edit(e => e.replace(new vscode.Range(fix, fix.translate(0, 3)), '3')));
        await until(() => diagnostics().length === 0, 'diagnostic cleared');
        report.checks.push('edit-recheck');
        const invoke = (suffix, ...args) => vscode.commands.executeCommand('vscode.execute' + suffix, doc.uri, ...args);
        const hover = await invoke('HoverProvider', pos);
        assert.ok(hover.some(item => item.contents.some(x => x.value?.includes('fn twice(n: Int)'))));
        report.checks.push('hover');
        const defs = await invoke('DefinitionProvider', pos);
        assert.ok(defs.some(x => (x.range ?? x.targetRange).start.line === 1));
        report.checks.push('definition');
        const rename = await invoke('DocumentRenameProvider', pos, 'twiceValue');
        assert.equal(rename.get(doc.uri).length, 2);
        report.checks.push('rename-preview');
        const symbols = await invoke('DocumentSymbolProvider');
        assert.ok(symbols.some(x => x.name === 'twice'));
        report.checks.push('symbols');
        const completions = await invoke('CompletionItemProvider', pos);
        assert.ok(completions.items.some(x => x.label === 'twice'));
        report.checks.push('completion');
        const changes = await invoke('FormatDocumentProvider', { insertSpaces: true, tabSize: 4 });
        assert.ok(changes.length >= 1);
        report.checks.push('format');
        await vscode.commands.executeCommand('workbench.action.files.revert');
        await vscode.commands.executeCommand('workbench.action.closeActiveEditor');
        report.success = true;
        save();
    } catch (e) {
        report.error = String(e.message).slice(0, 200);
        save();
        throw e;
    }
}

module.exports = { run };
