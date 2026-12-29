# 订单纠错实验 · An order repair workshop

目标是一次找出可独立修正的问题。一次只接收一份无表头的两列订单，列为品名和数量。用 0.17 开发工具进入 [examples/stationery](../examples/stationery)。练习用的五个模块与文件清单均在这里。原先演示每行首错的 orders.eidrap 仍可单独运行。

## 1 · 从错误报告反查输入

```text
eidra test checkout.eidrap
eidra build checkout.eidrap
eidra run checkout.eidra --project checkout.eidrap --engine ref
eidra run checkout.eidra --project checkout.eidrap --engine vm
```

打开 [shipment.eidra](../examples/stationery/shipment.eidra)，先读 pending。第一件商品的名称包含 🌠、逗号、换行和一对引号。文字里的 \n 在执行后才是一个换行。CSV 引号里的换行不结束记录。预期报告如下。

```text
R2 C2 @17 integer - enter an integer
R4 C1 @23 duplicate - item already accepted
R4 C2 @35 range - use 1..999
R4 C3 @37 extra - remove extra fields
R5 C1 @43 name - enter item
R5 C2 @44 integer - enter an integer
R5 C3 @48 extra - remove extra fields
R6 C2 @55 missing - add quantity
Accepted 3/7 | units 9 | issues 8
```

R 和 C 分别是从 1 开始的逻辑记录和字段。@ 从 0 开始数解码后的 CSV 原文码点，包含原始引号，CR 和 LF 各计一次。它不是 Eidra 字面量里的字符位置，也不是编辑器的 UTF-16 列号。第 6 行缺数量，@55 指向品名之后的插入点。

第 2 行的“夹”数量无效，第 3 行同名订单仍能计入。第 4 行的品名已在第 1 行通过，数量为零，且有多余列。只改其中一项仍无法计入。第 5 行同时缺名称、数量格式不对并有多余列。对每行依次检查品名、数量和首个多余字段，每组最多一条错误。按输入顺序打印，无需排序。只有三组都通过才累加件数、登记名称。

## 2 · 改一行，再运行

在 [checkout.eidra](../examples/stationery/checkout.eidra) 的 main 中只替换这一行，保留 test 里的原始反例。

```text
let source = shipment.repaired();
```

保存并重跑上面四条命令。修复后的七个数量为 3、1、2、6、5、8、4。应看到 `Accepted 7/7 | units 29 | issues 0`。普通 CLI 还会在末尾单独打印 main 返回的错误数 8 或 0。使用 --json 时分别看 data.output 和 data.value。业务错误数量不等于进程退出码。

在 VS Code 同时打开 table、rules、ledger、shipment、checkout 五个 .eidra 文件。从 ledger.audit 跳转到定义。尝试把 main 的输入改成整数 7，类型检查应在调用的 source 上报告 E1301。恢复文本输入后诊断消失。在集成终端执行上面的命令。编辑器没有自动运行订单的权限。

## 3 · 换一份合成订单

在 shipment 模块另写一个返回 Text 的函数，修改 main 调用它。例如输入 `"A,x\nA,1\nA,2"`。首行数量格式错误，第二行通过，第三行重复。尝试给最后一个字段加上未闭合引号。此时行边界不可信，只报告 CSV 语法错误，不显示先前业务结果。无需外部文件读取和网络访问。

## How the modules fit together

* [shipment](../examples/stationery/shipment.eidra) supplies two separate synthetic inputs. Select pending or repaired in main. The project reads no user CSV files.
* [table](../examples/stationery/table.eidra) maps decoded cells to source coordinates. [rules](../examples/stationery/rules.eidra) returns one fixed-shape decision per row. Empty names fail. Names compare exactly without normalization. The quantity must pass readInt and be in 1..999. Missing fields use the end of the preceding field. Only the first surplus column is marked.
* [ledger](../examples/stationery/ledger.eidra) checks duplicates only against earlier accepted rows. Its bounded scan permits 1..64 rows and at most 4096 cells. Empty input and batch or cell overflow give document codes without invented field positions. Syntax errors take precedence. No partially parsed document escapes.
* [checkout](../examples/stationery/checkout.eidra) separates reporting tasks from pure rules. Compare [before](../examples/stationery/pending.txt) with [after](../examples/stationery/repaired.txt). Only coordinates, codes, hints and totals are printed. The CLI still returns an issue count separately.

## Reproduce the evidence

From the project root with a local .local scratch directory, run `python3 -I -B qa/workshop.py NEW_BIN OLD_BIN` using 0.17.0-alpha.1 and 0.16.0-alpha.1 binary directories. The test builds independent raw fields, sums Unicode scalar lengths, checks the reviewed decisions and injects a separate CRLF example into a temporary copy. No user data is read. It compares compiled images with reference execution, including steps and allocation charges. Both engines share CSV primitives. The checks do not establish general equivalence.

Two intentional mistakes expose different bugs. Counting rejected names creates a false duplicate on row 3 and nine errors. Printing quantity before item preserves all eight lines and totals but fails exact ordering. The editor harness invokes the packaged CLI from an isolated VS Code extension test and displays VM output as text. It also checks extension diagnostics, definitions and the actual verification command. See [host observations](workshop-host.json). The linked ledger.audit remains proof_unknown. Contracts on rules.inspect are runtime checks.

For the optional editor test, use a fresh project-local .local/workshop directory with the stationery files, freight carton.eidra and manifest.eidra, and the matching bin folder. Point eidra.executable in an isolated VS Code profile to that CLI. Use the repository editors/vscode as extensionDevelopmentPath and qa/workshop.test.js as extensionTestsPath. Disable other extensions and telemetry. The test saves changes only in the scratch copy. Recreate that copy before another run.
