# One opaque role parameter · Edition 1 experiment

## Problem and decision

Two intake streams need exactly the same closing operation on checked lists. Duplicating module functions risks divergent rejection order. A family of generated monomorphic functions would need a specialization cache, limits on recursively generated types and stable names in receipts and source maps. A module exposing Int instead loses the role before checking. Choose a single rigid binder, checked once and shared after erasure. All allowed substitutions already have the same checked Int layout. This decision does not cover heterogeneous payloads or generic arithmetic.

## Static semantics

* Only a pure fn other than the entry main may declare exactly `<T: role>`. The spelling T is fixed. No global keyword or explicit call-site type arguments. Unqualified T denotes the binder only inside this declaration, including clauses and local annotations. A conflicting local module alias T is rejected. Qualified aliases elsewhere retain their ordinary identity.
* A type mentioning T is T, List<T>, Result<T> or Result<List<T>>. At least one input must mention T. No record field containing T, nested binder, generic task, generic callback or generic admit target. Concrete parameters may coexist. Ordinary calls preserve arity, labels, effects, bounds and evaluation order.
* For a direct call strip matching constructors at the first parameter mentioning T. The remaining type must be a distinct integer R, or the enclosing rigid T when forwarding. Substitute R at every occurrence and check all arguments by exact source identity. No inference from result context or from erased Int. No overload or instance search. Expose the instantiated signature on a use, the abstract signature on the declaration.
* In the body T is opaque. It may be stored, iterated, indexed, passed through checked results, or forwarded to a compatible abstract parameter. No equality, arithmetic, scalar formatting, conversion to a concrete owner type, wrap or unwrap. Even an owner module may not inspect an arbitrary T. Existing fixed-identity functions are unchanged.
* Lower exactly once. T becomes Int, Result<T> becomes IntResult, and other envelopes lower recursively using existing EIR/EIB 1 layouts. No new runtime type arguments, per-instance code, or changed budget rules. Old tools reject the new binder. Declaration and linked source identity remain visible to project review. No proof rule for parametricity. Unsupported targets return proof_unknown.

## Closing policy and falsification

The caller evaluates arguments left to right, once each. A trap while evaluating the second argument propagates even if the first is a failed Result. In the function, honor the first batch error, then capacity, then the extra item error. Accept at most 4096 items. Appending copies the old list and leaves the original intact.

| Call | Decision |
| --- | --- |
| Checked receipts plus checked Returned | infer counts.Returned |
| Checked damage plus checked Damaged | infer counts.Damaged at the same declaration |
| Receipts plus checked Damaged or foreign Returned | reject the second argument |
| Plain integer list, record, missing evidence or different envelope | reject at the first incompatible argument |
| Qualified module alias of the same identity | accept |
| Function narrowed to one concrete role | recheck every consumer and report changed interface |
| Wrong classification before typing, or a matched observer swap | independent negative controls remain necessary |

## 退瓶补录与复核 · dev.2

在 [五模块例程](../examples/closing) 中，退回和损耗各自经过分类，再交给同一组函数补录。首个含 T 的形参决定角色，后续实参必须保持身份。把损耗补录传给退回列表会在实参处触发 E1301。若在分类前交换两个文本，程序仍能编译，首笔退款从 325 变成 225。两执行器均由 closing#refund 检出。库存旧反例也保留，构造与读取同时互换时项目测试仍可通过，独立探针读到 2，预期为 9。

From the checkout root with a trusted Go toolchain, Python 3 and a fresh .local directory, run the following. PRIOR_LIST_BIN refers to d287ca4 and OLD_020_BIN to 0.20.0-alpha.1. Each directory contains the CLI and auditor. Use an installed VS Code executable for the last command in a fresh checkout.

```sh
mkdir -p .local bin
go build -o bin/ ./cmd/...
go test ./...
python3 -I -B qa/closing.py bin "$PRIOR_LIST_BIN"
python3 -I -B qa/depot.py "$OLD_020_BIN" bin
python3 -I -B qa/journal.py bin
python3 -I -B qa/closinghost.py "$VSCODE"
```

Windows and native Linux builds under WSL2 Ubuntu produced identical closing image SHA-256 `98d9eafd68e91da045c389a67dcef01f0ad65541b45eba869a57d35868db89cf`. The reference evaluator and VM agreed with an independent 10 × 10 input table and with a duplicated concrete implementation. The desk example returned 325, excess_damage, row_3_range and row_2_syntax in order. Across batch and settle, sharing reduced source from 1705 to 1054 bytes and the complete example image from 7427 to 6303 bytes. Both four-ticket runs used 1138 steps and 37053 allocation charge units. These are deterministic budget counters. No latency or peak memory improvement was measured.

The previous list checkpoint ran the concrete control and rejected the new binder (E1100) and its image (E3200). Both platforms replayed the 0.20 journal fixture and rebuilt its image byte for byte (`cdc43f4054677382999feff16b194abd159af1555b8435f410fa9bd36e9faba7`). Both auditors accepted the unchanged crates eidra.receipt/1 (`c0116b67c272532113dfccf04a2ed5f0eaecf8f79b300f7ca1b80b2496009aac`). An added newline invalidated it with E4101. Its 1000 scalar inputs apply only to crates. Five composite journal targets stayed unknown.

Narrowing batch.close to Returned broke the damage caller. Lowering only the private capacity threshold to two retained the API, marked evidence stale and failed both project test runs. A failed compilation preserved the last runnable image. The checker rejects arithmetic on T and mixed identities. Runtime postconditions check individual calls. Direct verification of batch.append, batch.close and settle.refund returned proof_unknown. No general equivalence, compiler correctness or parametricity proof follows.

[Windows VS Code 1.135.0](closing-host.json) checked separate inferred signatures, binder navigation, a wrong patch and repair, and unknown verification at both the declaration and caller. WSL2 emitted a pre-existing configuration warning at startup. No host settings were changed. Standalone Linux hardware and a Linux editor remain untested. Development evidence only.
