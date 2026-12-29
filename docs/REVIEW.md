# Replaying a library review · 0.13.0-alpha.1

Static project previews never run candidate code. Use review only on trusted local examples. In examples/loom run

    eidra review loom.eidrap --replace cloth=nextcloth,bundles=nextbundles --function dispatch:cloth.count
    eidra review loom.eidrap --replace cloth=nextcloth,bundles=double --function dispatch:cloth.count --json

Use the first command with --expect followed by the recorded reportSha256 to recompute and compare. Repeat with identical source bytes, tool version, entry and target. The digest covers the evidence object serialized by Go encoding/json without a trailing newline. It identifies an observation, not an authenticated statement. Pin the binary separately. No saved report can run a command. The CLI writes only to standard streams.

For each valid snapshot run project tests under both engines, with one normal project fuel budget per engine and first failure per run. Separately generate and independently replay a finite receipt for the selected entry and function. Attempt to replay the newly generated baseline receipt on the candidate. A missing or unsupported target provides no proof. Source identities refer to linked closures. The declaration comparison marks edited contract tokens without deciding implication. Compiler, engines, checker and kernel share a typed frontend. No check proves equivalence or covers all callers.

Exit 0 means the observed checks passed. Exit 1 means a structural rejection, observed failure, counterexample or replay mismatch. Exit 2 covers invalid usage. Exit 3 indicates incomplete evidence. A baseline that cannot link stops the review. A rejected replacement has no execution evidence.

## VS Code

Save stdout from the second command as failed.json outside the project. The expected exit is 1. With the extension enabled in a trusted window, open the original dispatch.eidra, then the JSON. Run **Eidra: Show Review from Active JSON**. The output panel labels the report as historical. It executes nothing. The two informational markers identify batch#exact on line 6 only when one open file matches the reported unit name and exact SHA-256. Mixed line endings or unsaved changes can prevent matching. Source edits clear the markers. The viewer does not authenticate the JSON or verify dependency freshness. Recompute with --expect before relying on it.

In the example, a double deduction of 10 cm changes two pairs to one. Both finite receipts for cloth.count cover 101 admissible inputs. Neither receipt checks bundles.pairs. The old receipt is generated from the original linked entry in memory. A rejected replay on changed code is expected and does not by itself fail the review. The project assertions detect this regression. For a structural failure try just --replace bundles=nextbundles. For incomplete evidence select dispatch:bundles.pairs. A matching digest also reproduces failing reviews and never overrides their exit status.

## 重放与证据范围

在可信样例目录执行上面的命令。第一条检查联合升级。第二条故意重复扣除裁边量，退出码为 1。用 --expect 加上报告中的 reportSha256 重新计算，同一失败报告即使摘要匹配也保持失败。仅核验 dispatch 链接快照内的 cloth.count，适用范围是 0 到 100 的整数。两个执行器均发现 batch#exact 失败。旧回执来自本次对原源码的重新验证，并非用户磁盘上任意旧证书。

在项目外保存第二条的标准输出，打开 dispatch.eidra 和报告 JSON，运行 Eidra: Show Review from Active JSON。历史标记只对应唯一匹配的已打开文件，编辑后清除。报告不证明行为等价、逻辑蕴含、编译器或完整项目正确。