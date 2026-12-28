# 0.7.0-alpha.1 · TechABJ

[Ordinal collections](COLLECT.md) · [Example](../examples/monitor) · [Migration](UPGRADE.md)

The four-file monitor retains original rejection lines through screening and grouping. Five deterministic 200-row batches are compared to a separate Python calculation. qa/collect.py checks the 4096 boundary, empty results, callback ordering, effect restrictions, imports and the old function name. The numeric policy alone has finite evidence over −100..100. Changing its upper bound fails at 80. The list function observed returns proof_unknown. Both engines share the front end, budgets and primitives.

[VS Code 1.135.0 on Windows](collect-host.json) resolved four cross-file targets and caught and cleared E1401 and E1319 after edits. Two earlier activations timed out. Initialization now allows 20 seconds and closes the child on failure. Ordinary requests keep the 5-second limit. The successful run took 228 ms to activate. The original cause remains undetermined.

The Windows benchmark below uses the protocol in COLLECT.md. Times in ms are p50 / p95 from 32 pairs, excluding compilation. Logical charges are deterministic budget units. Timings depend on the host.

| Rows | Engine | push | collect | Charge before → after |
|---|---|---|---|---|
| 64 | ref | 0.775 / 1.691 | 0.585 / 1.189 | 341728 → 148096 |
| 64 | VM | 0.569 / 1.308 | 0.547 / 1.139 | 341728 → 148096 |
| 256 | ref | 5.052 / 7.643 | 2.859 / 4.164 | 3716320 → 582784 |
| 256 | VM | 4.107 / 7.283 | 2.087 / 4.518 | 3716320 → 582784 |
| 360 | ref | 6.734 / 8.019 | 3.032 / 4.167 | 7021856 → 818240 |
| 360 | VM | 6.329 / 7.555 | 2.780 / 3.891 | 7021856 → 818240 |

At 512 and 1024 rows the original traps E2002. Collection succeeds at 1162368 and 2321536 units respectively. No timings compare a failure with a success. Persistent cache remains disabled. No claim of vulnerability scanning, model calls or whole-program proof.

监测示例在过滤后仍能定位原始行。有限校验仅覆盖数值策略的 201 个输入。解释器和虚拟机的差分结果不能证明整个程序。

## Earlier milestone

### 0.6.0-alpha.1 · TechABJ

[Key-preserving folds](FOLD.md) | [Records](RECORDS.md) | [Migration](UPGRADE.md)

The 0.5 reconciliation example queried three predefined SKUs. Appending C|27 did not add a group to that report. The new four-file stocktake groups previously unseen SKU labels and accounts for all nine synthetic rows, including the malformed row. The report order is A, B, empty, C.

qa/fold.py checks both engines against expected summaries and a separate Python calculation for four order-sensitive sensor workloads. Negative controls change the initializer key, step key, precondition, imports, effects, signatures and numeric policy. internal/vm/fold_test.go tests interruption, slot validation and API inputs up to 4096 rows. These are correctness tests. [Windows VS Code 1.135.0](fold-host.json) exercised scalar key completion, reducer navigation, errors and repair.

Only limits.within over −100..100 has finite evidence here. The mutant fails at 50. Both engines share key checks, primitive operations and the typed front end. Folding, the whole program and compiled artifacts remain unproved. Persistent cache disabled. No claim of vulnerability scanning, external model calls or TechCode integration.

按实际流水生成分组，新货号不再被示例中的固定名单遗漏。分组初始化和更新都检查键值。仅限额函数的 201 个输入经过有限校验。
