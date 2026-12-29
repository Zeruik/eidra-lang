# finite-role-selector/1 · development semantics

## Why this fragment

A receiving desk holds a previously checked count and a proposed correction. Locked orders keep the previous result. Otherwise an earlier error takes priority and two successes select the correction. A private selector can return the old count or reverse error priority while signatures, role instances and project examples stay green. A runtime assertion checks only observed calls. An external oracle catches mistaken requirements but cannot certify the source. Enumerating actual owners' entire integer spaces or treating role constructors as axioms would obscure the trust boundary.

Use a finite abstraction of two already checked outcomes. The only observable payload relation here is equality. With two inputs there are at most two distinct successes and two distinct errors. The alphabet is ok(0), ok(1), error(a), error(b), in that order. Booleans range over false then true. A row is one assignment in parameter order with the last parameter changing fastest. No extra syntax or file access. The report certifies these finite representatives for one typed source declaration only. No claim about all program inputs, identity or reachability through a particular constructor.

## Admission

* Pure generic fn with exactly two leading Result<T> parameters and zero to eight Bool flags, returning Result<T>. Require explicit requires and ensures. Contract expressions and an optional guard use only Boolean literals, flags, !, &&, ||, Bool equality/inequality and builtin isOk on named outcomes. Postconditions also allow equality/inequality of named outcomes and must collectively mention result. No user-defined isOk, error literals, match, calls in contracts, concrete payloads, lists or tasks.
* Optional initial if with no else and one return of either input. Then two try bindings (one for each input, in either order), then succeed with one call passing both bound values in either order to a pure <T: role>(T,T)->T helper whose entire body returns either parameter, without contracts. No recursion or unchecked dead paths. The helper may be private. Resolve its exact linked name.
* A false target precondition excludes the row. The guard can return directly. Otherwise the first failed try propagates its original error, or the helper selects a success. Check all ensures on every admissible return. Both success and rejection must occur, and the helper must actually run. Failure gives a representative counterexample. Missing coverage, unsupported structure, limit or evaluator disagreement gives proof_unknown with no receipt.
* At most 4096 rows and 1,000,000 work units. Charge a conservative fixed 32 plus the number of predicate and guard expression nodes per row, before enumeration. This is an admission ceiling, not runtime fuel. Receipt rows use dash for exclusion or the exact outcome. Bind the rule, alphabet, helper, qualified target, obligations and complete linked source digest. A new rule in the v1 envelope leaves existing receipt bytes unchanged.
* The reference producer runs typed source on erased input values. The standalone kernel re-parses and rechecks the source, derives the full table with independent symbolic tokens and compares canonical bytes. They share the typed frontend, shape admission and wire format. No lowered code, runtime value library or producer in the auditor. Rerun the original source for every replacement. Source digest alone changing gives E4101. Invalid rows or a false contract reject the old receipt. A new proof never follows merely from matching signatures.
* CLI replay synthesizes a fresh role in a disposable regression source for the failing abstract row. The call is a representative, not a claim about a specific business constructor. The original text-classification, matched reader/writer swap and equal-value reversal limitations still apply.

## Compatibility

Existing 0.21 images and eligible scalar v1 receipts remain readable. The 0.21 checker rejects newer role laws. Earlier development examples with list laws, and every generic declaration outside this narrow shape, remain unknown. No new permissions, specialization, generic tasks or changed runtime comparison costs.

## 入库修订 · Reproduce

在 [五模块入库例程](../examples/receiving) 中，纸箱和插页使用相同的修订规则，各自保留独立类型。锁定时需要有效的原值，未锁定时首先传播原值错误，再处理补录。两个成功值同时存在时调用私有函数选取新值。校验器使用两种成功值和两种错误代号作为代表，逐行核对约定。它不会为业务构造函数、任意调用者或全部输入签发证明。

Use an isolated copy of examples/receiving. Link explicitly first because verify takes a source snapshot. Keep that exact file for audit. Choose fresh output names for another run.

```sh
eidra link desk.eidra --project receiving.eidrap --out snapshot.eidra
eidra verify snapshot.eidra --function policy.reconcile --out policy.receipt.json
eidra-audit snapshot.eidra policy.reconcile policy.receipt.json
eidra test receiving.eidrap --engine ref
eidra test receiving.eidrap --engine vm
```

Copy policy.eidra to trial.eidra in the same disposable directory. Change the guard to `if locked && isOk(patch) { return base; }`. Run the replacement review without modifying the baseline.

```sh
eidra review receiving.eidrap --replace policy=trial --function desk:policy.reconcile --json
```

To reproduce the witness, put the trial in another copy as policy.eidra, link to changed.eidra and run the following. A failed test is expected.

```sh
eidra replay changed.eidra --function policy.reconcile --out regression.eidra
eidra test regression.eidra --engine vm
```

### Windows development observations

| Replacement | First representative counterexample | Project tests on both engines |
| --- | --- | --- |
| Private helper selects earlier value | ok(0), ok(1), false | failed |
| Reverse the try order | error(a), error(b), false | failed |
| Ignore lock on bad patch | ok(0), error(a), true | passed |

Each reported failure required agreement on the first row and qualified obligation from independent kernel evaluation. A synthetic role in the generated test reproduced each failure in both engines with the original tests removed. The unchanged snapshot admitted 24 of 32 rows. Eight locked rows with invalid original outcomes were excluded. Its receipt SHA-256 was `31cd47ad7c3a1f9970415c553e2519d5b431c25c775f15b896e8ae862094923a`. Receipt bytes depend on the entire linked snapshot, including line endings. An added newline invalidated it. An altered helper, alphabet, exclusion or obligation was rejected. The 4096-row variant admitted 3072 rows. A ninth flag, excessive predicate cost, dead unsupported branch, recursion or missing coverage yielded proof_unknown.

The independent Python business oracle checked 72 concrete cases. Weakening the keep obligation to compare result with itself while changing the lock guard allowed the new contract and project tests to pass. For report(2, 501, 3, 4, true) both engines returned cartons_high but the oracle required 1. Review reported a contract edit. This is a real limit on the meaning of any receipt. Equal-value provenance and pre-classification swaps remain outside the claim.

把锁定条件和约束同时改错，有限回执依然可以通过。应保留独立业务预期。32 行代表表与 72 组业务测试属于不同证据，不能相加。正常四笔入库运行计费为 543 步和 14720 分配单位，不表示执行速度。

For regression from a fresh repository root with trusted binaries and an existing .local folder, use `go test ./...`, `python3 -I -B qa/receiving.py OLD_BIN bin` and `python3 -I -B qa/closinghost.py CODE receivinghost bin`. OLD_BIN is 0.21.0-alpha.1. CODE is an installed VS Code executable. The [Windows editor session](receiving-host.json) verified both role hovers, an unknown caller, a finite callee, stale checks, counterexample and identical receipt after repair. The earlier packing program and its list laws remain unknown.
