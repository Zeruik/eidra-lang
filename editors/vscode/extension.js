'use strict';

// A small LSP client for the bundled feature set. No npm runtime dependencies.
const vscode = require('vscode');
const { spawn } = require('node:child_process');
const path = require('node:path');
const fs = require('node:fs');

const selector = { language: 'eidra', scheme: 'file' };
const uri = doc => doc.uri.toString();
const range = x => new vscode.Range(x.start.line, x.start.character, x.end.line, x.end.character);
const textEdit = x => vscode.TextEdit.replace(range(x.range), x.newText);
const supported = doc => doc.languageId === 'eidra' && doc.uri.scheme === 'file';
let active;

class Client {
    constructor(executable, diagnostics) {
        this.diagnostics = diagnostics;
        this.pending = new Map();
        this.documents = new Set();
        this.next = 0;
        this.buffer = Buffer.alloc(0);
        this.dead = false;
        const env = {};
        for (const k of ['SystemRoot', 'WINDIR', 'TEMP', 'TMP', 'TMPDIR', 'LANG', 'LC_ALL']) {
            if (process.env[k]) env[k] = process.env[k];
        }
        this.child = spawn(executable, ['lsp'], {
            cwd: path.dirname(executable), shell: false, windowsHide: true, env,
            stdio: ['pipe', 'pipe', 'ignore']
        });
        this.child.on('error', () => this.stop());
        this.child.on('exit', () => this.stop());
        this.child.stdin.on('error', () => this.stop());
        this.child.stdout.on('data', bytes => this.read(bytes));
    }

    read(bytes) {
        this.buffer = Buffer.concat([this.buffer, bytes]);
        while (this.buffer.length) {
            const end = this.buffer.indexOf('\r\n\r\n');
            if (end === -1) {
                if (this.buffer.length > 4096) this.stop();
                return;
            }
            const m = /^Content-Length: (\d+)$/i.exec(this.buffer.subarray(0, end).toString('ascii'));
            if (!m || Number(m[1]) > 4 * 1024 * 1024) return this.stop();
            const stop = end + 4 + Number(m[1]);
            if (this.buffer.length < stop) return;
            try {
                const reply = JSON.parse(this.buffer.subarray(end + 4, stop).toString('utf8'));
                this.buffer = this.buffer.subarray(stop);
                if (reply.method === 'textDocument/publishDiagnostics') {
                    const p = reply.params;
                    if (!this.documents.has(p.uri)) continue;
                    this.diagnostics.set(vscode.Uri.parse(p.uri), p.diagnostics.map(d => {
                        const item = new vscode.Diagnostic(range(d.range), d.message, vscode.DiagnosticSeverity.Error);
                        item.code = d.code;
                        item.source = 'eidra';
                        return item;
                    }));
                } else if (this.pending.has(reply.id)) {
                    const ticket = this.pending.get(reply.id);
                    clearTimeout(ticket.timer);
                    this.pending.delete(reply.id);
                    if (reply.error) ticket.reject(new Error(reply.error.message));
                    else ticket.resolve(reply.result);
                }
            } catch {
                return this.stop();
            }
        }
    }

    send(message) {
        if (this.dead) throw new Error('Eidra language service is offline');
        const data = Buffer.from(JSON.stringify({ jsonrpc: '2.0', ...message }));
        if (data.length > 2 * 1024 * 1024 || this.child.stdin.writableLength > 4 * 1024 * 1024) {
            this.stop();
            throw new Error('Eidra input queue exceeded the local limit');
        }
        this.child.stdin.write(Buffer.concat([Buffer.from('Content-Length: ' + data.length + '\r\n\r\n'), data]));
    }

    request(method, params) {
        if (this.dead || this.pending.size >= 64) return Promise.reject(new Error('Eidra is unavailable'));
        const id = ++this.next;
        return new Promise((resolve, reject) => {
            const timer = setTimeout(() => {
                this.pending.delete(id);
                reject(new Error('Eidra request timed out'));
            }, method === 'initialize' ? 20000 : 5000);
            this.pending.set(id, { resolve, reject, timer });
            this.send({ method, id, params });
        });
    }

    sync(doc, close = false) {
        if (this.dead || !supported(doc)) return;
        const key = uri(doc);
        const known = this.documents.has(key);
        const tooBig = !close && (doc.lineCount > 262144 || Buffer.byteLength(doc.getText()) > 262144);
        if (close || tooBig) {
            if (known) this.send({ method: 'textDocument/didClose', params: { textDocument: { uri: key } } });
            this.documents.delete(key);
            this.diagnostics.delete(doc.uri);
            if (tooBig) this.diagnostics.set(doc.uri, [new vscode.Diagnostic(
                new vscode.Range(0, 0, 0, 0), 'Eidra source exceeds 256 KiB', vscode.DiagnosticSeverity.Error
            )]);
            return;
        }
        this.documents.add(key);
        const textDocument = { uri: key, version: doc.version };
        const text = doc.getText();
        if (!known) {
            this.send({ method: 'textDocument/didOpen', params: { textDocument: { ...textDocument, languageId: 'eidra', text } } });
        } else {
            this.send({ method: 'textDocument/didChange', params: { textDocument, contentChanges: [{ text }] } });
        }
    }

    stop() {
        if (this.dead) return;
        this.dead = true;
        for (const ticket of this.pending.values()) {
            clearTimeout(ticket.timer);
            ticket.reject(new Error('Eidra language service stopped'));
        }
        this.pending.clear();
        if (this.child.exitCode == null) this.child.kill();
    }
}

// Render a historical report. Never run commands, resolve paths or load imports from JSON.
function registerReview(context) {
    const checks = vscode.languages.createDiagnosticCollection('eidra-review');
    const panel = vscode.window.createOutputChannel('Eidra Review');
    let displayed = false;
    function clear() {
        if (!displayed) return;
        displayed = false;
        checks.clear();
        panel.appendLine('Editor state changed. Historical markers cleared. Re-run the CLI before relying on this report.');
    }
    context.subscriptions.push(checks, panel,
        vscode.workspace.onDidCloseTextDocument(clear),
        vscode.workspace.onDidChangeTextDocument(e => { if (e.contentChanges.length) clear(); }),
        vscode.commands.registerCommand('eidra.showReview', () => {
            clear();
            const doc = vscode.window.activeTextEditor?.document;
            if (!doc || doc.getText().length > 4194304) throw Error('Open an Eidra review JSON document up to 4 Mi characters.');
            const report = JSON.parse(doc.getText());
            const data = report?.data, e = data?.evidence;
            if (report?.command !== 'review' || e?.schema !== 'eidra.review/1' ||
                !/^[a-f0-9]{64}$/.test(data.reportSha256)) throw Error('Expected eidra review --json output.');
            const lines = ['Historical report, not authenticated. Replay with --expect ' + data.reportSha256,
                'Caller compilation accepted: ' + e.impact.accepted, 'Behavior equivalence and logical implication unknown.'];
            const markers = new Map();
            if (e.oracle) {
                lines.push('Declared examples only | stdin SHA256 ' + e.oracle.stdinSha256);
                for (const row of e.oracle.rows) lines.push(row.id + ' ' + row.call + ' => ' + row.expected + ' | ' + row.requirement);
                for (const lib of e.impact.libraries || [e.impact]) lines.push(lib.library + ' contract edits ' + JSON.stringify(lib.contractEdits ?? null));
                if (typeof e.helperSourceChanged === 'boolean') lines.push('Selector helper changed ' + e.helperSourceChanged);
            }
            if (e.rejection) lines.push((e.impact.file || 'candidate') + ' ' + e.rejection.code + ' ' + e.rejection.message);
            for (const row of e.impact.entries) lines.push(row.entry + ' ' + row.status + ' | old evidence ' + row.evidence);
            for (const side of ['before','after']) {
                const snap = e[side];
                if (!snap) { lines.push(side + ' not run'); continue; }
                const f = snap.finite;
                lines.push(side + ' ' + f.function + ' ' + f.status +
                    (f.status === 'proved-in-subset' ? ' ' + f.admissible : ' visited ' + f.visited) + '/' + f.domainSize);
                if (f.counterexample) lines.push('Witness ' + f.counterexample.call);
                if (snap.selectorDetail) {
                    const detail = snap.selectorDetail;
                    lines.push(f.rule + ' ' + f.selector.alphabet.join(', ') + ' | helper ' + f.selector.helper + ' ' + detail.helperSha256);
                    for (const clause of detail.clauses) lines.push(clause);
                    if (f.receiptSha256) lines.push('Receipt ' + f.receiptSha256 + ' | exclusions by first false requires ' + JSON.stringify(detail.excludedByFirstFalse || {}));
                }
                const examples = (snap.cases || []).map(x => ({
                    command: 'oracle ' + x.engine + ' ' + x.id,
                    status: x.status + (x.actual ? ' observed ' + x.actual : '') + (x.diagnostic?.start ? ' at ' + x.location.unit + ':' + x.diagnostic.start.line : ''),
                    diagnostic: x.diagnostic, data: {location: x.location}
                }));
                for (const test of snap.projectTests.concat(examples)) {
                    const d = test.diagnostic, loc = test.data?.location;
                    lines.push(test.command + ' ' + test.status + (d ? ' ' + d.code + ' ' + (d.obligation || d.message) : ''));
                    if (!d?.start || !loc || !/^[a-z][a-z0-9_]{0,79}$/.test(loc.unit)) continue;
                    const matches = vscode.workspace.textDocuments.filter(t => supported(t) &&
                        path.basename(t.fileName) === loc.unit + '.eidra' &&
                        require('node:crypto').createHash('sha256').update(t.getText()).digest('hex') === loc.unitSha256);
                    if (matches.length !== 1) { lines.push('No unique open source with matching digest.'); continue; }
                    const target = matches[0], line = d.start.line - 1;
                    if (!Number.isInteger(line) || line < 0 || line >= target.lineCount) continue;
                    const note = new vscode.Diagnostic(target.lineAt(line).range,
                        'Historical ' + side + ' ' + test.command + ' ' + (d.obligation || d.message),
                        vscode.DiagnosticSeverity.Information);
                    note.code = d.code;
                    note.source = 'eidra-review';
                    if (!markers.has(target)) markers.set(target, []);
                    markers.get(target).push(note);
                }
            }
            lines.push('Baseline receipt on candidate: ' + e.baselineReceiptOnCandidate);
            if (e.replayDiagnostic) lines.push(e.replayDiagnostic.code + ' ' + e.replayDiagnostic.message);
            panel.clear();
            for (const line of lines) panel.appendLine(line.replace(/[\u0000-\u001f\u007f]/g, ' '));
            panel.show(true);
            displayed = true;
            for (const [target, notes] of markers) checks.set(target.uri, notes);
            return lines;
        }));
}

async function activate(context) {
    if (!vscode.workspace.isTrusted) return;
    registerReview(context);
    const settings = vscode.workspace.getConfiguration('eidra').inspect('executable');
    const executable = settings?.globalValue;
    if (!executable) return;
    if (!path.isAbsolute(executable) || !fs.statSync(executable).isFile()) {
        throw new Error('Choose an absolute path to your trusted Eidra executable in user settings');
    }
    const diagnostics = vscode.languages.createDiagnosticCollection('eidra');
    const client = active = new Client(executable, diagnostics);
    context.subscriptions.push(diagnostics, { dispose: () => client.stop() });
    try {
        await client.request('initialize', { processId: null, capabilities: {} });
    } catch (error) {
        client.stop();
        throw error;
    }
    client.send({ method: 'initialized', params: {} });
    const query = (method, doc, position, extra = {}) => client.request('textDocument/' + method, {
        textDocument: { uri: uri(doc) }, position, ...extra
    });
    const lang = vscode.languages;
    const work = vscode.workspace;
    context.subscriptions.push(
        work.onDidOpenTextDocument(d => client.sync(d)),
        work.onDidChangeTextDocument(e => client.sync(e.document)),
        work.onDidCloseTextDocument(d => client.sync(d, true)),
        lang.registerHoverProvider(selector, {
            async provideHover(doc, position) {
                const item = await query('hover', doc, position);
                if (item) return new vscode.Hover(new vscode.MarkdownString().appendCodeblock(item.contents.value, 'eidra'), range(item.range));
            }
        }),
        lang.registerDefinitionProvider(selector, {
            async provideDefinition(doc, position) {
                const loc = await query('definition', doc, position);
                if (loc && client.documents.has(loc.uri)) return new vscode.Location(vscode.Uri.parse(loc.uri), range(loc.range));
            }
        }),
        lang.registerRenameProvider(selector, {
            async prepareRename(doc, position) {
                const target = await query('prepareRename', doc, position);
                if (!target) throw new Error('Select a local or function name');
                return { range: range(target.range), placeholder: target.placeholder };
            },
            async provideRenameEdits(doc, position, newName) {
                const version = doc.version;
                const edit = await query('rename', doc, position, { newName });
                if (!edit || version !== doc.version) return;
                const changes = new vscode.WorkspaceEdit();
                changes.set(doc.uri, edit.changes[uri(doc)].map(textEdit));
                return changes;
            }
        }),
        lang.registerCompletionItemProvider(selector, {
            async provideCompletionItems(doc, position) {
                const items = await query('completion', doc, position);
                return items.map(item => {
                    const opt = new vscode.CompletionItem(item.label, item.kind === 25 ? vscode.CompletionItemKind.TypeParameter : item.kind === 5 ? vscode.CompletionItemKind.Field : item.kind === 3 ? vscode.CompletionItemKind.Function : vscode.CompletionItemKind.Keyword);
                    opt.detail = item.detail;
                    return opt;
                });
            }
        }, '.'),
        lang.registerDocumentFormattingEditProvider(selector, {
            async provideDocumentFormattingEdits(doc) {
                const version = doc.version;
                const edits = await query('formatting', doc);
                return version === doc.version ? edits.map(textEdit) : [];
            }
        }),
        lang.registerDocumentSymbolProvider(selector, {
            async provideDocumentSymbols(doc) {
                const items = await query('documentSymbol', doc);
                return items.map(x => new vscode.DocumentSymbol(x.name, '', x.kind === 5 ? vscode.SymbolKind.Class : vscode.SymbolKind.Function, range(x.range), range(x.selectionRange)));
            }
        })
    );
    const checks = lang.createDiagnosticCollection('eidra-contracts');
    const watched = new Map();
    const invalidate = changed => {
        for (const [owner, check] of watched) {
            if (!check.inputs.has(uri(changed))) continue;
            const note = new vscode.Diagnostic(new vscode.Range(0, 0, 0, 0),
                'Source changed. Verify ' + check.name + ' again before relying on the previous result.',
                vscode.DiagnosticSeverity.Warning);
            note.source = 'eidra';
            note.code = 'W4102';
            checks.set(owner.uri, [note]);
        }
    };
    context.subscriptions.push(checks,
        work.onDidCloseTextDocument(doc => {
            watched.delete(doc);
            checks.delete(doc.uri);
            invalidate(doc);
        }),
        work.onDidChangeTextDocument(({document: doc, contentChanges}) => {
            if (contentChanges.length) invalidate(doc);
        }),
        vscode.commands.registerCommand('eidra.verifyAtCursor', async () => {
            const editor = vscode.window.activeTextEditor;
            if (!editor || !supported(editor.document)) return;
            const doc = editor.document;
            const version = doc.version;
            const result = await client.request('textDocument/eidraVerify', {
                linkedSnapshot: true, textDocument: { uri: uri(doc), version }, position: editor.selection.active
            });
            if (doc.isClosed || doc.version !== version || version !== result.version ||
                require('node:crypto').createHash('sha256').update(doc.getText()).digest('hex') !== result.sourceSha256) {
                throw new Error('Document changed during verification. Verify again.');
            }
            const v = result.verification;
            const inputs = new Set([uri(doc)]);
            for (const unit of result.units || []) {
                const dep = work.textDocuments.find(d => supported(d) && uri(d) === unit.uri);
                if (!dep || dep.isClosed || dep.version !== unit.version ||
                    require('node:crypto').createHash('sha256').update(dep.getText()).digest('hex') !== unit.sourceSha256) {
                    throw new Error('Linked source changed during verification. Verify again.');
                }
                inputs.add(unit.uri);
            }
            watched.set(doc, { name: v.function, inputs });
            const failure = v.counterexample;
            let message = failure ? failure.call + ' - ' + v.diagnostic.message :
                v.diagnostic ? 'Unproved - ' + v.diagnostic.message :
                v.function + ' verified on ' + v.admissible + '/' + v.domainSize + ' inputs under its preconditions. Source subset only.';
            if (v.selector) {
                message += ' Finite role representatives ' + v.selector.alphabet.join(', ') +
                    '. Helper ' + v.selector.helper + '. No constructor or caller proof.';
            }
            if (v.coverage) {
                const c = v.coverage;
                message += ' ' + c.excluded + ' excluded, ' + c.bypassed + ' early returns, ' + c.called + ' policy calls.';
            }
            const loc = range(result.range || result.declaration);
            const severity = failure ? vscode.DiagnosticSeverity.Error :
                v.diagnostic ? vscode.DiagnosticSeverity.Warning : vscode.DiagnosticSeverity.Information;
            const note = new vscode.Diagnostic(loc, message, severity);
            note.source = 'eidra';
            note.code = v.diagnostic?.code || v.rule;
            checks.set(doc.uri, [note]);
            if (v.diagnostic && editor === vscode.window.activeTextEditor) {
                editor.selection = new vscode.Selection(loc.start, loc.end);
                editor.revealRange(loc);
            }
            return result;
        }));
    work.textDocuments.forEach(doc => client.sync(doc));
    return { ready: true };
}

async function deactivate() {
    if (!active || active.dead) return;
    try {
        await active.request('shutdown', null);
        active.send({ method: 'exit' });
        active.child.stdin.end();
    } catch { active.stop(); }
}

module.exports = { activate, deactivate };
