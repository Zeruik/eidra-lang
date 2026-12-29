# Reviewing a contract in the editor · 编辑器契约审查

Use the bundled VS Code extension with the matching trusted executable configured in user settings. Open examples/fail/seats.eidra. Place the cursor on vacant(6) in main. Go to Definition locates the declaration. **Eidra: Verify Contract at Cursor** checks the callee, selects the failing postcondition and reports E2101 with vacant(6). Change return 1 to return 0. Run the command again on vacant. All seven inputs satisfy the contract. Even a comment invalidates the displayed result. Check again before relying on the edited document.

在可信工作区加载配套扩展，将用户设置 eidra.executable 指向已核验的绝对可执行路径。打开 examples/fail/seats.eidra，光标停在 main 的 vacant 调用名上。F12 跳到声明，命令面板执行 Eidra: Verify Contract at Cursor 会定位失败条款。满座时应剩零席，修改实现并重新验证。编辑后 W4102 说明上一次结果已过期。每个打开的文档保留最近一次显式检查，关闭即清除。命令不读取其它文件，不保存证书，不调用模型。

## Offline review

Run in a private directory with fresh output names. The first command is expected to return 1. Replay exports a complete copy including comments. Fix only the implementation in case.eidra, then run the remaining commands.

```sh
./bin/eidra verify examples/fail/seats.eidra --function vacant --json
./bin/eidra replay examples/fail/seats.eidra --function vacant --out case.eidra
# Edit case.eidra here. Keep the generated test.
./bin/eidra test case.eidra
./bin/eidra verify case.eidra --function vacant --out first.receipt.json
./bin/eidra-audit case.eidra vacant first.receipt.json
```

Add a comment and repeat the last command. E4101 rejects a receipt differing from the newly derived canonical receipt only at its 64 hexadecimal source digest characters. The diagnostic cannot distinguish an edit from a forged digest. A different row, malformed encoding or failed derivation remains rejected. Only byte-for-byte equality is accepted. The unchanged finite-int-bool/1 rule covers the selected source function under its preconditions. Shared frontend, compiler, emitted bytecode, machine code, protocol clients and editor are outside that proof.

## Protocol

A server advertising experimental.eidraVerify = 1 accepts a textDocument/eidraVerify request with textDocument.uri, textDocument.version and position in UTF-16 units. Supply an open, well-typed document. A function reference selects its declaration, otherwise the enclosing declaration is used. Invalid targets and stale versions return -32602. The result has version, sourceSha256, declaration, verification and a range for diagnostics. Clients must reject mismatched versions or text digests. The extension uses the editor buffer, which can differ from saved bytes including a BOM. Only the CLI exports receipts for exact file bytes. The request runs only on demand within existing case and work limits. proof_unknown is inconclusive.

## Open modules in 0.10

For a server advertising experimental.eidraVerifyOpen = 1, include linkedSnapshot = true on textDocument/eidraVerify to select the enclosing function in the importing unit. All transitive imports must be open siblings. No file is opened by URI. The response includes linkedSha256 and units, with URI, version and sourceSha256 for each reachable buffer. Check every version and digest before showing a result. Discard it on any input edit or close. The verification receipt digest refers to the linked source, which depends on the chosen entry unit. Use the CLI to export the same snapshot. A failed policy proof returns an inconclusive consumer report. Inspect the leaf separately to reproduce the cause.

## Reproduction

Run python3 -I -B qa/receipt.py bin after creating .local in a clean installation. For the VS Code development host test copy examples/fail/seats.eidra to .local/host/sample.eidra and set the isolated user executable setting. Use editors/vscode as extensionDevelopmentPath and qa/verify.test.js as extensionTestsPath. Inspect .local/host/result.json. No external model or account is needed.
