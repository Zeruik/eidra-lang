# Eidra link/1 · Explicit units / 显式多文件链接

Edition 1 remains the execution language. Link/1 is a source composition step. Work inside a private project directory. For the stock replenishment example start in examples/restock with the trusted CLI on your process PATH or use its absolute executable path.

```sh
eidra link plan.eidra --units stock,packing --out linked.eidra --json
eidra test linked.eidra
eidra run linked.eidra --engine ref
eidra compile linked.eidra --out order.eib
eidra run order.eib
eidra verify linked.eidra --function packing.cartons --out box.receipt.json
eidra-audit linked.eidra packing.cartons box.receipt.json
```

## Boundaries and resolution

* The entry and up to seven explicitly allowed siblings are ordinary files in the current directory. Use lower-case ASCII identifiers starting with a letter, then letters, digits or underscores, up to 80 bytes excluding .eidra. No paths, directory walks, package lookup, links to other directories, startup actions or network. Use an exclusive trusted directory and ordinary files. Never use a shared mutable directory. A source import alone grants no read permission. The CLI checks the graph and writes a new source only with --out. Existing files stay intact.
* After edition 1; write zero or more import NAME; declarations. The root is a file of top-level functions, tasks and tests or a single named module. Each imported NAME.eidra must declare exactly one nonempty module NAME. Import names are contextual. No wildcard or aliases. Reject duplicate imports, unused allowlist entries outside the reachable graph, self edges, cycles, missing units and unqualified access across files. Imports are direct. A dependency of a dependency is invisible without a direct edge. Multiple routes to the same unit include it once. Qualified calls retain edition 1 signature, task and runtime contract checks.
* Inputs and final linked source each have a 256 KiB aggregate limit. The ordinary lexer and checker limits still apply. A stable depth-first walk follows source import order. Each unit retains its body and has a comment recording its logical name and exact input SHA-256. Reordering --units does not affect output. Any reachable byte edit changes the linked digest and invalidates a previous receipt. No persistent cache. Relink before building, running or verifying. Existing bundles and EIB files are immutable snapshots, including source comments. Link diagnostics identify the unit and original position. Runtime locations refer to the bundle.
* LSP clients open siblings before following definitions. Only open documents sharing the same URI directory are considered. URI strings never trigger a read. Dependency changes or close events recompute importing document diagnostics. Use F12 on a qualified function name. Linked consumers support diagnostics and definition lookup. Verify at Cursor supports a fresh open snapshot as described in [RECEIPTS.md](RECEIPTS.md). Formatting and rename remain deferred for consumers. Use the linked snapshot for CLI verification. Single-file sources remain supported.
* Only eligible bounded leaf functions can receive finite-int-bool/1 receipts. Callers with function calls remain unproved. Neither linking, execution engines, effect checks nor tests establish a whole-program proof.

## 中文操作说明

在 examples/restock 目录执行上面的命令。入口显式导入库存模块，库存模块导入包装模块。命令行必须逐一授权所有依赖名，拒绝路径、循环、重复及未授权读取。链接仅生成普通源码快照，不运行程序。修改任意依赖后请重新链接到新文件。编辑器仅解析同目录已打开的文件，在函数名上按 F12 跳转。完整回执绑定链接后的源码。跨函数组合和链接器本身尚未证明。
