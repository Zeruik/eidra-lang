# Eidra 0.21.0-alpha.1 · Shared inventory rules / 共享库存规则

TechABJ · zeruik@qq.com · Unsigned preview for personal local evaluation of trusted inputs under the [license](https://github.com/Zeruik/eidra-lang/blob/v0.21.0-alpha.1/LICENSE). No redistribution or commercial use. No model, account or network required for the examples.

This preview adds [direct lists of distinct integers](https://github.com/Zeruik/eidra-lang/blob/v0.21.0-alpha.1/docs/ROLE-LISTS.md) and one [opaque role parameter](https://github.com/Zeruik/eidra-lang/blob/v0.21.0-alpha.1/docs/ROLE-PARAMETER.md) on pure functions. The first role-bearing input fixes T. All other uses must match that module-qualified identity. Supported shapes are T, List<T>, Result<T> and Result<List<T>>. No generic arithmetic, tasks, record fields containing T or explicit specialization. Each declaration shares one lowered body. [Project reports](https://github.com/Zeruik/eidra-lang/blob/v0.21.0-alpha.1/docs/ROLE-INSTANCES.md) include private forwarding and count at most 256 distinct function and role pairs per linked entry. E1339 rejects the next pair.

Verify the archive digest and MANIFEST.sha256 before use. Keep 0.20 and original sources for [rollback](https://github.com/Zeruik/eidra-lang/blob/v0.21.0-alpha.1/docs/UPGRADE.md). Old tools cannot load images embedding new syntax. In a private copy of the extracted package, run these commands from a shell. On Windows use the corresponding bin/eidra.exe executable.

```sh
cd examples/stock
../../bin/eidra project stock.eidrap
../../bin/eidra build stock.eidrap --json
../../bin/eidra test stock.eidrap --engine ref
../../bin/eidra test stock.eidrap --engine vm
../../bin/eidra run dispatch.eidra --project stock.eidrap --engine ref
../../bin/eidra run census.eidra --project stock.eidrap --engine vm
```

Dispatch returns 9 and census 16. In readings.eidra replace values[len(values) - 1] with values[0]. The same six and two logical instances now yield 20 and 20. Run the tests again and restore the original. Rebuild every entry after changing imports. A failed build leaves prior snapshots usable. An unexpected existing output pair triggers E3002. Inspect it and move both files aside before rebuilding.

本预览仅供个人本地评估。请先核对校验清单，保留旧工具和原始源码。货架、预订、损耗都叫 Count，类型身份包含所属模块。在 balance.eidra 把 booked.checked(reserved) 改成 damage.checked(reserved) 会触发 E1301。若在分类前就把补录文本互换，退瓶例程仍可编译，首笔退款从 325 变成 225。实例列表也无法证明读数顺序正确。请结合独立业务预期和项目测试检查。

Generic verification remains proof_unknown. A finite receipt covers only its specified source function and domain. Runtime checks and test results provide no proof of the compiler, VM or entire program. Budget counters are not speed measurements. 泛型组合仍未证明，有限回执不能外推到完整程序。
