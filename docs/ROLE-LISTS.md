# Direct nominal lists · Edition 1 development specification

## Workload and alternatives

A recycling depot receives a single stream of returned container counts and a separate stream of unusable counts. One integer per observation is enough. A record remains preferable for correlated rows (see journal). No order correspondence between these streams is assumed.

| Choice | Static boundary | Engineering and runtime trade-off |
| --- | --- | --- |
| One-field record or module forwarding today | Exact expanded shape | Every sample needs a wrapper, projection and record allocation. A forwarding module alone cannot make a forbidden list type legal. |
| Monomorphized functions | Check an instance per type argument | Need syntax, type substitution, stable instance names, finite instantiation limits and evidence identity. May duplicate code even when roles erase alike. |
| Restricted type variable over roles | Check an abstract body once | Would need binder scope, inference at callbacks, owner constraints and diagnostics for ambiguous or unused variables. Shared Int layout only justifies representation, never owner authority. |
| Closed element family with module aliases (selected) | Existing concrete signatures, exact qualified elements | One checked shape per list, unchanged execution instructions. No per-element wrapper or additional runtime role tags. No generic user-defined functions. |

The current parser expects ( after a function name. The resolver expands concrete aliases and the checker compares canonical signatures. Neither generic substitution nor constraint solving exists. Previously literal, alias and mapper acceptance also differed from recognition of the resulting list type. A single eligibility rule must cover all four.

## Rules

Let R be a distinct integer identity (declaring module, declaration name). Let E range over Int, Bool, Text, R or a valid bounded record. Aliases expand before comparison. List<E> is invariant. List<S> equals List<T> iff S equals T. Result<List<E>> preserves this equality. Lists of results, nested lists, list fields, direct rendering of roles, role equality, arithmetic, role group keys and implicit coercions remain excluded.

* For n from 1 through 4096, [e1,...,en] has type List<E> iff every element has type E. push(xs,e) preserves List<E> for matching E. Index and snapshot iteration bind E. len returns Int. Empty mapped output retains E. No new empty literal.
* Given xs of type List<A>, collect maps pure (Int,A) -> B with optional pure (Int,B) -> Bool. gather maps pure (Int,A) -> Result<B> to Result<List<B>>. A and B must be eligible. Positions start at one. Preserve order, first failure and normal traps. No partial success. No callback gains wrap or unwrap authority. Existing parameter, allocation, fuel and 4096-item limits apply.
* Erase only after checking. R maps to Int, Result<R> to IntResult and List<R> to List<Int>. Result<List<R>> therefore uses the existing boxed success with List<Int> payload. No new opcodes. Source identity, module replacement, IDE signatures and receipt binding use the original types. A main result containing a role is rejected through any envelope.
* Static compatibility does not determine provenance. A wrong integer can still be classified by its owner. Existing finite rules are unchanged. Unsupported verification returns proof_unknown.

## Cross-module matrix

| Producer | Consumer | Outcome |
| --- | --- | --- |
| counts.Returned | local or exported alias of counts.Returned | accept including literal, push, mapping and gather |
| List<counts.Returned> | List<Int>, List<counts.Damaged> or List<other.Returned> | E1301 even though layouts match |
| Result<List<counts.Returned>> | Result<List<counts.Damaged>> | E1301 with value.ok[] |
| role mapper | keep callback for a different role | E1319 |
| checked mapper returning a list | gather | E1328 |
| private role | name from another module | E1212 |
| imported role or alias | foreign wrap or unwrap | E1334 |
| List<R> | main, directly or in Result | E1335 |
| unchanged 0.20 source / receipt | new tool | identical layout and independent replay on the tested snapshot |
| new list source / image | 0.20 | reject unsupported type / reject embedded source |

## Return depot / 退瓶核算

每笔结算由两组独立的数量记录组成。入库与损耗逐列解析，各列保持自己的角色，先检查入库，遇到错误立即停止。每笔有效净退瓶按 25 分计算。两列无需等长。若交换原始文本流，类型系统无法推断业务意图。若需要每一行的对应关系，请沿用 journal 的组合记录。

From a trusted local checkout with Go 1.27.5 and Python 3.12, supply the 0.20 bin directory as OLD_BIN. Use a private VS Code profile via the runner in a fresh checkout.

```sh
mkdir -p .local
go build -o bin/ ./cmd/...
python3 -I -B qa/depot.py "$OLD_BIN" bin
python3 -I -B qa/depot_cost.py "$OLD_BIN" bin
python3 -I -B qa/depothost.py "$VSCODE_EXECUTABLE"
cd examples/returnsbin
../../bin/eidra build depot.eidrap --json
../../bin/eidra run desk.eidra --project depot.eidrap --engine ref
../../bin/eidra run desk.eidra --project depot.eidrap --engine vm
```

The four outputs are 250, excess_damage, row_2_range and row_2_syntax. Error positions refer to the failing stream. Change counts.credit(receipts) to counts.credit(rejects) to get E1301 at rejects with path value[]. Repair before running. Changing both the producer signature and its mapper pushes the diagnostic to the unchanged consumer. Changing only the mapper fails at value.ok[]. Keeping the API and editing source whitespace still makes old linked evidence stale.

## Evidence • 0.21.0-dev.1

Native Windows and WSL2 Linux builds on one laptop matched for 84 independent Python oracle cases, both execution engines and the generated depot EIB SHA-256 `7b1e44026d6692a993307b946f55265ba96ed72faf4cae15eeb777e3c8a20db1`. [Windows VS Code 1.135.0](depot-host.json) exercised missing imports, definitions and hovers, the misplaced role, repair and unknown verification. No independent hosted Linux or Linux editor run for this checkpoint.

* The old journal EIB `cdc43f4054677382999feff16b194abd159af1555b8435f410fa9bd36e9faba7` and crates receipt `c0116b67c272532113dfccf04a2ed5f0eaecf8f79b300f7ca1b80b2496009aac` matched 0.20 bytes. Both auditors accepted the old eidra.receipt/1 and a changed linked source failed E4101. The new source and embedded image failed E1107 and E3200 on 0.20.
* The prior 1000-input crates check applies only to crates. No receipt rule was added. settle.refund, intake.deposits and counts.credit returned proof_unknown. A bounded Int function with an exact postcondition passing a list through user callbacks also remained unknown. Go tests check source identity after lowering, erased instruction types, formatting, callback identity, private aliases, fuel cutoffs, 4096 and overflow, first rejection and unmasked traps.
* Swapping untyped streams still compiles and turns 250 into excess_damage. Both engines fail depot#cents. The earlier paired constructor and observer swap still passes public journal tests while the private check sees 2 instead of 9. Storage identity cannot establish input provenance.

## Controlled comparison

All three versions run the same generated integer stream, a checked gather and an ordered sum. Each cell gives execution steps / allocation charge / EIB bytes. The plain control lacks nominal protection. The record implementation gave identical measurements on 0.20. Expected sums and failures were checked against Python. Each engine agreed on every row.

| Items | Int | Direct role | Single-field record |
| --- | --- | --- | --- |
| 1 | 29 / 1248 / 838 | 31 / 1248 / 880 | 33 / 1440 / 922 |
| 256 | 3599 / 115488 / 3955 | 4111 / 115488 / 3997 | 4623 / 164640 / 4039 |
| 4096 | 57359 / 1835808 / 50923 | 65551 / 1835808 / 50965 | 73743 / 2622240 / 51007 |
| 4096, first rejected | 4112 / 787392 / 50924 | 4112 / 787392 / 50966 | 4112 / 787392 / 51008 |

Per accepted sample the direct form saves two steps and 192 charge units versus a record. It still spends two more steps than plain Int for classification and extraction. Early rejection showed no charge or step savings. The meter is deterministic and does not measure elapsed time, physical memory or compiler throughput. Image size includes source. The initial comparison reused an output name and correctly received E3002. The runner now assigns a separate output to each case and tool.
