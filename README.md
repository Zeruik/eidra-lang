<img src="assets/mark.svg" width="84" alt="Eidra">

# Eidra Language · 0.22.0-alpha.1

[0.22 evaluation preview / 个人评估预览](docs/PREVIEW-022.md) · [Independent business expectations / 独立业务预期与回执重验](docs/REVIEW-CASES.md) · [Six examples / 六项入库预期](examples/receiving/desk.cases)

[Finite selector receipts / 有限选择器回执](docs/FINITE-SELECTOR.md) · [Receiving / 入库修订](examples/receiving)

[Postconditions for opaque roles / 不透明角色后置条件](docs/ROLE-LAWS.md) · [Packing corrections / 装箱修订](examples/packing)

[Static role instances / 静态角色实例](docs/ROLE-INSTANCES.md) · [Stock allocation / 库存分配](examples/stock)

[Shared role functions / 受限角色参数](docs/ROLE-PARAMETER.md) · [Closing / 退瓶补录](examples/closing)

[Direct role lists / 独立角色列表](docs/ROLE-LISTS.md) · [Return depot / 退瓶核算](examples/returnsbin) · [Evaluation preview / 评估预览](docs/PREVIEW-021.md)

[Caller contracts and dependency review / 库存构造契约与依赖审查](docs/JOURNAL.md) · [Example / 示例](examples/journal)

[Typed inventory batches / 批量库存与字段身份](docs/ROLE-FIELDS.md) · [Evaluation guide / 评估指南](docs/PREVIEW-020.md)

[Checked classification / 账单校验](docs/ROLE-RESULTS.md) · [Distinct integer roles / 库存语义类型](docs/ROLES.md) · [Example / 示例](examples/balance) · [Five-module walkthrough / 五模块补货](docs/PREVIEW-019.md)

[Ordered labels / 调用参数核名](docs/LABELS.md) · [Bounded calls / 有界调用](docs/ADMIT.md) · [0.18 evaluation guide / 上版评估指南](docs/PREVIEW-018.md)

[Order repair workshop / 订单纠错实验](docs/WORKSHOP.md) · [Recoverable orders / 逐行校验](docs/RECOVERY.md) · [CSV text profile / 表格文本](docs/CSV.md) · [Catalogue / 展品目录](examples/catalogue) · [0.17 preview / 上一版预览](docs/PREVIEW-017.md)

[Typed outcomes / 带类型的结果](docs/TYPED-RESULTS.md) · [Batch outcomes / 整批校验](docs/BATCH.md)

[Room requests / 会议室预约](examples/rooms) · [Freight manifest / 货单验收](examples/freight)

[Snapshot traversal / 有界快照遍历](docs/TRAVERSAL.md) · [Checked exits / 受检循环退出](docs/EXITS.md)

[Dispatch board / 分区邮费](examples/dispatchboard) · [Cut list / 顺序裁料](examples/cutlist)

[Bounded nested records / 有界嵌套记录](docs/NESTED.md) · [Timetable / 时刻表](examples/timetable) · [Module aliases / 模块类型别名](docs/ALIASES.md)

[Gallery / 画展装框](examples/gallery) computes frame lengths with shared dimensions and distinct qualified item names. 运行四模块画展项目，核对框条长度与周长契约。

[Replayable migration review / 可重放迁移审查](docs/REVIEW.md) · [Coordinated library preview / 多库联合预检](docs/COORDINATED.md) · [Single library](docs/API-IMPACT.md)

**Define what must hold. Build what can be checked.**

Eidra is a small, offline programming language with checked arithmetic, named contracts, a reference interpreter and a portable bytecode VM. The finite checker can show where a contract fails and emit a receipt for independent replay. No API key or model is needed.

Eidra 是面向人和编程助手的离线语言实验。源码可以直接解释，也可以编译成可移植字节码。失败时可以定位到具体契约，把反例生成回归用例，再用独立程序复核新证书。

## Multi-entry workflow · 多入口工程

In [examples/studio](examples/studio) run the following with trusted 0.12 tools.

```sh
eidra project studio.eidrap --json
eidra test studio.eidrap --engine ref
eidra test studio.eidrap --engine vm
eidra build studio.eidrap
eidra build studio.eidrap --changed rates
eidra run budget.eidra --project studio.eidrap
```

The three sessions round separately to 2, 3 and 5 quarter-hour blocks. The bill is 5,750 cents. The [project guide](docs/PROJECTS.md) covers API visibility, selection and reproducibility. Only use trusted project directories. Module visibility provides no sandbox.

录音棚示例把工时和费用拆成两个入口。修改 rates 后只需重建费用入口。修改 minutes 后两个入口都要重建。请列出全部改动单元，不能确定时运行完整构建。项目检查、运行测试与有限证书的含义不同。

## Guarded calls · 提前返回与跨模块契约

In [examples/printshop](examples/printshop), a zero-page job or a free proof skips pricing. Both still owe a correct invoice. Run in that directory with trusted 0.11 tools.

```sh
eidra link batch.eidra --units invoice,dispatch,tariff --out shop.eidra
eidra run shop.eidra --engine ref
eidra compile shop.eidra
eidra run shop.eib --engine vm
eidra verify shop.eidra --function invoice.charge --out bill.receipt.json
eidra-audit shop.eidra invoice.charge bill.receipt.json
```

账单的 56 个输入中，4 个因前置条件排除，28 个提前返回，24 个调用计价规则。打开 invoice、dispatch 和 tariff 三个文件，在两个调用方分别执行 Verify at Cursor。修改共享计价规则会使两份结果过期。删除零页保护可重现 invoice.charge(0, false, false)。

[finite-guarded/1](docs/GUARDED.md) covers one pure early exit and one direct policy call. Unsupported code stays proof_unknown. No claim covers the entire batch, compiler or VM.

## Verify a consumer across modules · 跨模块复核

A late return can require manual review even when the refund is zero. In [examples/returns](examples/returns), routing.review projects its four inputs onto the three parameters of deposit.refund. It ignores empty returns and flags late returns, held damaged claims and held payouts of at least 250 cents. [The new rule](docs/CONSUMER.md) checks the actual call and independently reconstructs the row mapping. Start in examples/returns with trusted 0.10 tools.

```sh
eidra link queue.eidra --units routing,deposit --out linked.eidra
eidra run linked.eidra --engine ref
eidra compile linked.eidra
eidra run linked.eib --engine vm
eidra verify linked.eidra --function routing.review --out review.receipt.json
eidra-audit linked.eidra routing.review review.receipt.json
```

第 2、4、5 笔合成申请进入复核队列。有限核验覆盖 2,688 个满足前置条件的调用输入。另有 84 个输入被排除。证书仅覆盖指定的纯函数及其直接调用的退款规则，不覆盖主程序和编译器。

Open routing.eidra and deposit.eidra together in VS Code. Run Verify at Cursor inside review. Change `cents >= 250` to `cents > 250` and verify again to see `routing.review(10, 0, false, true)`. A change in either buffer makes the result stale. The editor snapshot includes the open dependency and the consumer. The CLI example also includes queue.eidra, so their receipt digests differ.

TechABJ 个人项目，源码公开的评估预览。仅供个人本地评估，可向原仓库贡献。未经许可不得再次分发。See [LICENSE](LICENSE).

## Verify both outcomes · 同时核验成功和失败

The [deposit example](examples/returns) refunds 25 cents per eligible cup. Empty returns take priority over lateness. A price-only comparison would miss a change from `empty` to `late`. The [finite-int-result/1 rule](docs/OUTCOME.md) checks the exact tag and payload for every admitted input and requires both success and failure to occur. The example policy has 1,344 admitted inputs and 42 exclusions. Only the policy is certified.

在 examples/returns 中使用 0.9 工具。退款策略需要同时核验金额和拒绝原因。即使所有成功退款金额相同，compare 也能找出错误码优先级的差异。只有指定的有限函数获得证书。运行整个程序时仍检查契约。

```sh
eidra link returns.eidra --units deposit --out batch.eidra
eidra run batch.eidra --engine ref
eidra compile batch.eidra
eidra run batch.eib --json
eidra verify batch.eidra --function deposit.refund --out refund.receipt.json
eidra-audit batch.eidra deposit.refund refund.receipt.json
```

In VS Code open deposit.eidra and verify refund at the cursor. Change the multiplier from 25 to 24 in its return statement. Verify again to find deposit.refund(0, 1, false). Restore the multiplier to reproduce the original receipt digest.

## Exhaustive result matching · 穷尽匹配

Eidra 0.8 adds [exhaustive IntResult matching](docs/MATCH.md). Published 0.7 tools do not parse the new form. The four [invoice](examples/invoice) files use integer cents, retain the first error and distinguish an accepted zero from rejection. Run these commands inside examples/invoice using 0.8 or newer.

0.8 支持穷尽匹配。请使用 0.8 或更新版本，在 examples/invoice 中运行。程序先检查数量，再处理单价。无效数量不会触发单价计算。第 2 行金额为零，仍计入成功交易。旧版本可继续使用原有的 valueOr，备用值仍会求值。

```sh
eidra link invoice.eidra --units billing,policy,ledger --out combined.eidra
eidra run combined.eidra --engine ref
eidra compile combined.eidra
eidra run combined.eib --json
eidra test combined.eib
eidra verify combined.eidra --function policy.allowed --out quantity.receipt.json
eidra-audit combined.eidra policy.allowed quantity.receipt.json
```

Only the numeric quantity policy is eligible for finite replay here. The matching logic is tested by execution. 仅数量策略的 111 个输入经过独立有限复核。此示例中的匹配函数超出范围，返回 proof_unknown。

[Upgrade and rollback · 升级与回退](docs/UPGRADE.md) · Inspect old images without executing them with `eidra inspect sample.eib --json`.

[Verify at Cursor and diagnose stale receipts](docs/RECEIPTS.md) | [编辑器按需验证与证书失效诊断](docs/RECEIPTS.md)

## Keep source lines through filtering · 保留原始行号

Open all four files in [monitor](examples/monitor) together. A pure mapper receives the original one-based ordinal and raw text. The optional predicate skips valid calibration controls but retains failures. The task reports rejected lines 3, 5 and 7. Station A contributes three measurements totaling 60. [Decision, costs and migration](docs/COLLECT.md)

在 `examples/monitor` 目录运行以下命令。程序将原始行号、测点与解析结果放进记录，只排除合格的校准行。即使筛选后位置改变，拒收报告仍指向原始第 3、5、7 行。只有数值策略可以在指定的 201 个输入上复核。整条处理流程由执行测试覆盖。

```sh
eidra link monitor.eidra --units sample,policy,stats --out joined.eidra
eidra run joined.eidra --engine ref
eidra compile joined.eidra
eidra run joined.eib --json
eidra test joined.eib
eidra verify joined.eidra --function policy.usable --out policy.receipt.json
eidra-audit joined.eidra policy.usable policy.receipt.json
```

## Discover groups as rows arrive · 按实际流水自动分组

The [stocktake example](examples/stocktake) now includes a new SKU, C. `foldBy(.sku, rows, totals.begin, totals.add)` visits every row and emits groups in order of first appearance. It checks that each reducer preserves its key. [Semantics and migration](docs/FOLD.md)

在 `examples/stocktake` 打开四个文件。输入 `foldBy(.` 时，在已有表达式中可补全适合作键的标量字段。切换货号不需要改写分组名单。第 8 行缺少货号，计入空键组。修改源码后用新文件名重新链接。

```sh
eidra link stock.eidra --units totals,entry,limits --out groups.eidra
eidra run groups.eidra --engine ref
eidra compile groups.eidra
eidra run groups.eib --json
eidra test groups.eib
eidra verify groups.eidra --function limits.within --out limit.receipt.json
eidra-audit groups.eidra limits.within limit.receipt.json
```

| SKU / 货号 | Accepted / 接受 | Rejected / 拒绝 | Net / 净变动 | Last line / 末行 |
|---|---:|---:|---:|---:|
| A | 3 | 1 | 5 | 6 |
| B | 2 | 1 | 15 | 7 |
| Empty / 空 | 0 | 1 | 0 | 8 |
| C | 1 | 0 | 27 | 9 |

Only the numeric policy has finite evidence over 201 inputs. 仅数值策略的 201 个输入可独立复核。分组运算及完整程序未被形式证明。

## Reconcile by SKU · 按货号对账

[Structural records](docs/RECORDS.md) keep the SKU, line number and checked adjustment together. In `examples/reconcile`, open report.eidra, entry.eidra, batch.eidra and limits.eidra. Try field completion after `item.` in the report. A record such as `record(line: 1, sku: "A", change: okInt(0))` has the same type when its fields are reordered. Initializers still run in written order.

在 `examples/reconcile` 中运行以下命令。每条记录携带货号、原始行号和调整结果。程序按货号汇总八行合成流水，A 净增 5 件，B 净增 15 件。第 3、4、8 行分别为格式错误、超限和结构错误。空货号组保留无法归类的行。修改后请用新文件名重新链接。

```sh
eidra link report.eidra --units batch,limits,entry --out summary.eidra
eidra run summary.eidra --engine ref
eidra compile summary.eidra
eidra run summary.eib --json
eidra test summary.eib
eidra verify summary.eidra --function limits.within --out range.receipt.json
eidra-audit summary.eidra limits.within range.receipt.json
```

Expect net changes of +5 for A and +15 for B. The blank SKU group contains the malformed row. Only the numeric policy has finite evidence for 201 inputs. 有限校验仅覆盖限额函数。记录和汇总程序尚未证明。

## Checked stock adjustments · 带错误原因的库存调整

[Result semantics](docs/RESULT.md) · In `examples/adjustments`, open ledger.eidra, row.eidra and limits.eidra. A signed stock correction can legitimately be zero. `readInt` returns an `IntResult` that preserves a quantity or a reason. Inspect `isOk` and `errorCode` or supply an explicit fallback with `valueOr`. The fallback is evaluated even on success.

进入 `examples/adjustments` 运行以下命令。程序从 100 件开始，接受 0、−7 和 12 三笔调整，报告空值、格式错误、溢出、超限和行结构错误，最终库存为 105。错误值可以跨模块传递，不能直接当整数相加。请用新文件名输出，修改后重新链接。

```sh
eidra link ledger.eidra --units row,limits --out joined.eidra
eidra run joined.eidra --engine ref
eidra compile joined.eidra
eidra run joined.eib
eidra test joined.eib
eidra verify joined.eidra --function limits.within --out within.receipt.json
eidra-audit joined.eidra limits.within within.receipt.json
```

Expected balance 105, three accepted adjustments and five distinct errors. Only `limits.within` has finite evidence over −100 through 100. 仅限额函数的 201 个输入经过有限校验，文本解析、结果处理和完整程序尚未证明。

## Delivery intake · 收货校验

[Text field rules](docs/FIELDS.md) · In `examples/intake`, open all three files for editor navigation. Split each synthetic line at a literal separator, check its shape and accept only canonical signed decimal quantities within the policy. `parseInt` returns a singleton list or an empty list. Check its length before indexing.

在 `examples/intake` 目录运行以下命令。示例按字面分隔符拆分字段，保留空字段，拒绝格式错误、整数溢出和超量的行。8 行中应拒绝第 2、3、4、6、7 行，合计 116 件。输入写在示例中，无文件读取权限。修改任一源码后重新链接，输出请使用新文件名。

```sh
eidra link intake.eidra --units delivery,policy --out joined.eidra
eidra run joined.eidra --engine ref
eidra compile joined.eidra
eidra run joined.eib
eidra test joined.eib
eidra verify joined.eidra --function policy.accepted --out q.receipt.json
eidra-audit joined.eidra policy.accepted q.receipt.json
```

Expect five rejected rows and 116 units. Only `policy.accepted` over 0 through 120 has finite evidence. Parsing and the full program remain unproved. 仅数值策略的 121 个输入可独立复核，解析器和完整程序尚未证明。

## Multi-file projects · 多文件工程

[Replenishment planner / 补货计划](docs/LINK.md) · Open the three files in examples/restock for cross-file diagnostics and F12. From that directory run `eidra link plan.eidra --units stock,packing --out linked.eidra --json`, then `eidra run linked.eidra`. Expected orders are 3, 0, 0 and 1 cartons. Relink after editing a dependency.

仅链接明确列出的同目录模块。链接不会执行导入代码。示例按库存、在途量和目标计算订箱数。七个依赖以内，每次修改后重新链接。编辑器只使用已打开的同目录文件。有限验证覆盖包装函数的 121 个输入，跨函数补货逻辑尚未证明。

## Start locally · 本地开始

Build with the [locked Go toolchain](toolchains.lock.json) using `go build -trimpath -buildvcs=false -o ./bin/ ./cmd/...`. Run from the repository root. Windows PowerShell accepts the same relative commands. Use fresh output names on repeat runs.

使用锁定版本的 Go 从根目录构建。已有原生工具的用户可以直接运行。输出文件默认拒绝覆盖。

```sh
./bin/eidra run examples/hello.eidra
./bin/eidra check examples/signal.eidra --json
./bin/eidra compile examples/signal.eidra --out sample.eib
./bin/eidra run sample.eib
./bin/eidra test sample.eib
./bin/eidra verify examples/signal.eidra --out sample.receipt.json
./bin/eidra-audit examples/signal.eidra normalize sample.receipt.json
```

The synthetic signal example returns **21** for five readings. Its function `normalize` has 17 possible inputs, of which 16 meet the precondition. 复核结果只适用于具名函数、原始源码和声明的有限域。编译器、机器码和需求本身均未获得形式证明。**EIB contains the full source, including comments.**

## Try a disagreement · 比较两份通过核验的实现

```sh
./bin/eidra compare examples/review/baseline.eidra examples/review/mutant.eidra --function normalize
```

Both satisfy an incomplete contract. At 9 one returns 8 and the other 7. Exit 4 requests review. 主示例补充了区间外的精确结果约束，可以拒绝错误实现。

## Architecture · 架构

```mermaid
flowchart LR
 S[UTF-8 source] --> F[Lexer · Parser · Types]
 F --> R[Reference interpreter]
 F --> I[EIR 1] --> B[EIB 1] --> V[VM]
 R --> P[Finite table]
 P --> K[Replay kernel]
 S --> K
 K --> A[Accept or reject]
 F --> D[JSON · LSP · MCP]
 style F fill:#141020,stroke:#A889FF,color:#F2EFFF
 style K fill:#141020,stroke:#5CC8FF,color:#F2EFFF
```

[Language](docs/SPEC.md) · [Verification](docs/VERIFICATION.md) · [Bytecode](docs/BYTECODE.md) · [Agent skill](.agents/skills/eidra-contracts/SKILL.md) · [Progress](docs/STATUS.md) · [Roadmap](docs/MASTER-PLAN.md)

Set the VS Code user setting `eidra.executable` to an absolute trusted binary path. The extension in editors/vscode uses full-document LSP sync. Other hosts can run `eidra mcp` over stdio. 仅在已授权的项目中启用，MCP 只接收内联文本。

© 2026 **TechABJ** · zeruik@qq.com · [Evaluation license](LICENSE) · [Third-party notices](NOTICE)

[Portable installation · 安装与回退](docs/RELEASE.md)

Historical 0.1.0-alpha capture · 首版历史截图

![Local report captured in Edge from actual Windows CLI output](assets/report.png)
