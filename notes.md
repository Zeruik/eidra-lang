# Eidra 0.20.0-alpha.1 · Inventory contracts / 库存构造契约

TechABJ · zeruik@qq.com · Personal local evaluation only. See [LICENSE](https://github.com/Zeruik/eidra-lang/blob/v0.20.0-alpha.1/LICENSE). No redistribution or commercial use. Unsigned evaluation preview for trusted inputs. No model, account or network is needed to run the examples.

Distinct integers now keep their module identity inside nested records, lists of records and checked results. Existing positional calls keep their meaning. A direct list of bare roles and generic functions remain unsupported. The [journal](https://github.com/Zeruik/eidra-lang/blob/v0.20.0-alpha.1/docs/JOURNAL.md) checks original columns against constructed values and error locations. Project replacement reports show possible dependencies of contracts on changed private helpers. Paths are static, capped at 32 per side and never establish behavioral equivalence.

Verify SHA256SUMS and the extracted MANIFEST.sha256 against trusted copies before execution. Keep 0.19 and its original sources for rollback. From the extracted root, use the following commands in a private copy.

```sh
cd examples/journal
../../bin/eidra run desk.eidra --project journal.eidrap --engine ref
../../bin/eidra build journal.eidrap --json
../../bin/eidra run desk.eidra --project journal.eidrap --engine vm
../../bin/eidra test journal.eidrap
```

Expect 5, r2_c2_negative and r1_c3_limit. For the [typed ledger](https://github.com/Zeruik/eidra-lang/blob/v0.20.0-alpha.1/docs/ROLE-FIELDS.md) use ledger.eidrap in examples/ledger. Install the bundled VS Code extension in a private profile, point eidra.executable at the extracted binary and open all four source files for navigation. 0.19 rejects new record sources and images. No new authority to read files.

Only crates on 0..999 and shortage on -20..20 have separate finite checks here. The typed frontend is shared. posting.parse, policy.agrees, load, balance and inbound return proof_unknown. Neither the full program nor compiler is proved. A matched swap in construction and observation can pass public tests while storing 2 instead of 9. Inspect the independent probe in qa/journal.py.

本版用于个人本地评估，保留 0.19 供回退，禁止商用和再次分发。请先核验下载摘要与包内文件清单。库存流水按原始行和列核对数量及拒绝原因，第二行第二列负数会返回 r2_c2_negative。替换模块时可追踪契约依赖的私有函数。若构造和读取同时交换两列，公开测试仍可能通过。两个有限检查分别针对装箱与补货函数，不能合并为全程序证明。其余组合流程仍为 proof_unknown。详见[升级与回退](https://github.com/Zeruik/eidra-lang/blob/v0.20.0-alpha.1/docs/UPGRADE.md)。
