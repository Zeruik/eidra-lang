# Ordered value laws for opaque roles · Edition 1 development draft

This describes dev.1. The [dev.2 finite selector rule](FINITE-SELECTOR.md) now covers a separate two-outcome fragment. All list laws here remain outside it.

## Need and alternatives

In stock, a private helper can choose the first observation instead of the last. The static instance set and all types remain identical. A length check misses both reordering and substitution. A second bug can preserve successful values while replacing a failure reason. The public generic function needs a way to state both obligations without depending on the owner module.

An owner comparator per type requires callback binding, effect checks and a different implementation for each owner. General equality inside bodies lets previously opaque algorithms select outputs based on hidden values. A provenance token per cell would distinguish equal readings, at the cost of a new representation and a policy for copies. Choose value equality limited to postconditions. No claim about object identity, provenance, confidentiality or proof of parametricity. Failure itself is observable.

## Rule

Inside an ensures expression of a pure fn with <T: role>, including nested match arms, permit == and != when both operand types are the same one of T, List<T>, Result<T>, Result<List<T>>. The result is Bool. This lexical permission does not propagate into called functions. Ordinary pure expressions, requires, assert, invariant, decreases, task bodies and tests retain the previous rules. No equality for explicit nominal types, IntResult, List<Int>, arbitrary records or foreign roles. No ordering, conversion, formatting or inspection of a role.

Compare scalar roles by represented integer. Lists require equal length and element equality at every position including duplicates. Checked outcomes require the same tag and either equal success payloads or exact error text. Failure never accesses a success payload. Use existing left-to-right evaluation, short circuiting and source spans. Argument evaluation traps are not captured. Both normal and early returns check ensures in order. A false postcondition gives E2101 and its qualified obligation. Mismatched source identities give E1301 at the incompatible operand before lowering. Equality outside its allowed scope gives E1307. Preserve E2001 for exhausted fuel.

Use the existing binary opcode after type checking. Charge one additional step per pair of list cells for equal lengths, before comparison, including early mismatch. Different lengths and tags need no scan. Compare errors using the existing text charge, floor of shorter byte length divided by 32. No comparison allocation. Constructing a list or result within a law pays its ordinary cost. Guards must short circuit before unsafe indexing or push at 4096. No extra role instances, permissions or file reads.

## Compatibility matrix

| Case | 0.21 | Development |
| --- | --- | --- |
| Scalar equality, generic functions without new comparisons | unchanged | identical EIB 1 and budgets |
| T or matching envelope equality inside generic ensures | E1307 | checked dynamically |
| Equality in executable code or direct concrete roles | E1307 | E1307 |
| Different modules sharing a short role name | reject | reject |
| Old image and unchanged eligible v1 receipt | replay | replay |
| Image embedding new law | rejects on source recheck | load after validation |
| Edited linked source | receipt stale | receipt stale |
| Generic target | proof_unknown | proof_unknown |

Role laws belong to the existing contract surface. Removing a law must show as a contract edit even with identical signatures. A private body change may leave both signatures and contracts identical while invalidating evidence. Hover should identify the postconditions at a specialized call. Behavioral equivalence and logical implication remain unknown.

## 装箱修订与独立反例

[装箱例程](../examples/packing) 按时段保存托盘数和标签数。修订函数先核对原记录和更新的错误顺序，再检查成功列表逐项等于新记录。末时段函数要求成功值等于末项。直接用 result == update 同时约束成功值、失败标签与原因。调用点悬停显示具体角色和前四个后置条件名，之后用省略号提示。旧库存程序的公开函数可新增以下约束，无需暴露角色的整数表示。

```eidra
ensures latest: match(base, .ok(x) -> result == correction, .err(e) -> result == base);
```

在原库存例中，私有函数改取首条会使 9、16 变成 20、20。加入上述约束后两个入口都在 readings.current#latest 报错。若首尾数值相同，取错记录仍可通过。装箱程序若在构造前交换两列，首笔结余从 3 变为 -3，后置条件全部满足，独立项目测试才检出。旧退瓶文本分类反例仍见 [受限类型参数](ROLE-PARAMETER.md)。

### Replay from a fresh checkout

Use a trusted 0.21.0-alpha.1 bin directory, a local Go toolchain and an installed VS Code executable. Tests edit only disposable synthetic copies.

```sh
mkdir -p bin .local
go build -trimpath -buildvcs=false -o bin/ ./cmd/...
go test ./...
go vet ./...
python3 -I -B qa/packing.py "$OLD_BIN" bin
python3 -I -B qa/closinghost.py "$CODE" packinghost bin
```

The Windows development run compared 60 input triples with a Python oracle. Returning the old batch, selecting the first slot and rewriting a rejection all failed at the indicated postcondition. Removing those clauses left the signatures unchanged and appeared in contractEdits. The unprotected first-slot mutation changed 3 to 1. CLI and decoded VM images matched the reference evaluator. Both engines share the primitive comparison routine. An independent oracle remains necessary.

The four-ticket run used 643 steps and 24878 allocation charge units with both laws, versus 537 and 21422 without them. A 4096-cell list scan added exactly 4096 steps and zero allocation charge compared with an equal-shaped scalar check. These are abstract costs only. The old 0.21 stock images rebuilt identically. The unchanged signal receipt replayed on both auditors and a newline invalidated replay with E4101. No generic receipt was produced.

The first CLI harness used an invalid receipt suffix and got E3100. The editor harness twice waited for all diagnostics to clear, overlooking W4102 on invalidated results. The corrected [Windows host test](packing-host.json) distinguishes type repair, stale caller and callee evidence, and proof_unknown after another check. No release or new file access.
