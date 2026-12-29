# Eidra 0.17.0-alpha.1 · 订单纠错与结构化 CSV

TechABJ 个人项目 · zeruik@qq.com · 源码公开的个人本地评估预览。保留 0.16 的程序和源码以便回退。仅按 LICENSE 使用，不授权再次分发或商用。

本版在内存中解析和写出带引号的 CSV，保留引号内换行和 Unicode。订单实验按逻辑行和字段列出问题，拒绝的行不占用品名。修正示例从 3/7 行、9 件、8 个问题变为 7/7 行、29 件、零问题。见 docs/WORKSHOP.md 和 docs/UPGRADE.md。

## Try the portable preview

Check the SHA-256 of the Windows amd64 ZIP or Linux amd64 tar.gz against SHA256SUMS. Extract to a fresh private directory. In examples/stationery run the packaged binary (append .exe on Windows).

```text
../../bin/eidra test checkout.eidrap
../../bin/eidra run checkout.eidra --project checkout.eidrap --engine vm
../../bin/eidra run checkout.eidra --project checkout.eidrap --engine ref
```

Change shipment.pending() to shipment.repaired() only in main, save and run again. The packaged VS Code extension source is in editors/vscode. Install side by side with 0.16. New CSV programs require 0.17. Personal local evaluation only under LICENSE. No redistribution or commercial license.

## Limits / 边界

This alpha is for evaluation. No production assurance, security sandbox, spreadsheet formula protection or general CSV file access. Text is bounded to 65536 UTF-8 bytes. csvTable accepts up to 4096 cells. The order example accepts 1–64 rows and reports at most three issues per row. Syntax errors reject the document. Coordinates count original Unicode scalars. The VM and interpreter share CSV primitives. CSV and ledger.audit remain proof_unknown. Tests and runtime contracts do not prove the compiler, the VM or whole programs.

仅处理内存文本，不新增文件权限。非法引号会导致整表拒绝。有限验证范围未扩大，不能将通过测试或运行时契约检查当作完整形式证明。
