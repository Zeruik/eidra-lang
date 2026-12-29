# Distinct integer roles · 库存中的语义类型

The 0.18 stock exercise uses two transparent Int aliases. Twelve on hand, five reserved and a target of ten require three units. Reversing the two values behind correct labels produces seventeen. Both are type correct. The test catches the second answer.

| Design | Composition and failures | Representation |
| --- | --- | --- |
| Transparent named Int | Easy arithmetic everywhere, aliases collapse before checking and give no swap diagnostic | Existing Int |
| Module-owned distinct Int | Factories and operations belong to the owner. Callers can store and forward values. Expected and actual qualified names identify a mismatch | Erase to Int after checking |
| Quantity with restricted type arguments | Can share algorithms over roles but still needs distinct markers and rules for inference, conversion and constraints | Could specialize or erase, with more layout and budget rules |

Choose module-owned integer roles for the experiment. A record with a distinct public field per role is already possible but clients can construct it directly and it allocates a record.

## Initial development rule

The [checked classification extension](ROLE-RESULTS.md) now permits a single role inside Result, including the output of admit. The original exclusions below describe the first checkpoint.

Inside a module, [export] type OnHand = distinct Int; introduces a fresh identity per qualified declaration. Existing type aliases still expand transparently, including aliases of roles. A type reference follows the current import and visibility rules. Only the defining module may wrap(-> OnHand, n) from Int and unwrap(-> OnHand, value) to Int, even through aliases. These contextual forms evaluate the operand once with its original effects. No implicit conversion, arithmetic, indexing, equality or text conversion on a role. Use ordinary module functions for policy and projection. No security or runtime secrecy guarantee.

Allow exact roles in parameters, returns, local bindings and forwarding. Keep the executable main result representable in the existing CLI. Exclude role fields, lists, result payloads and integer ranges on roles. Admission can check other bounded Int slots but cannot produce a role payload. Existing parameter labels, positional calls, strict preconditions and budgets remain active. Each conversion costs one expression tick and no boxed value. No new image opcode. Old tools cannot parse new forms. Functions using roles remain outside finite verification.

The trust boundary is the initial classification of a raw integer. Constructing a stock count from the wrong raw input can still pass. Keep an independent business assertion.

## Replay on Windows · 0.19.0-dev.1

From a checkout with Go 1.27.5, Python 3.12, a writable .local scratch directory and the trusted 0.18 tools in OLD_BIN, build with `go build -o bin/ ./cmd/...`. Run `python -I -B qa/roles.py bin OLD_BIN`. In [examples/balance](../examples/balance), with the development bin on PATH, run:

```sh
eidra run warehouse.eidra --project stock.eidrap --engine ref
eidra build stock.eidrap
eidra test stock.eidrap --engine vm
```

The provider quantities owns both roles. The ledger forwards exact values without opening them. The warehouse binds each count once at acquisition.

| Change | Observed result |
| --- | --- |
| 0.18 transparent aliases, correct arguments | [3, 13, 0] |
| Correct labels with reversed values in the transparent variant | [17, 7, 24], reorder#normal fails on both tools |
| Preview replacing only quantities with distinct declarations | Two return types and two parameter slots changed. The correct project compiles with stale evidence and unknown behavior. The swapped project fails in warehouse. Original inputs remain unchanged |
| Swap classified values on the new implementation | E1301 at committed with and without labels. Expected quantities.OnHand, found quantities.Reserved |
| Swap raw inputs inside the two factory calls | Still compiles. The business assertion catches [17, 7, 24] |
| Negative stock at construction | Both engines stop at quantities.shelf#nonnegative |

The independent oracle fills outstanding reservations and then the shelf one item at a time for 180 combinations. Both engines agree on those outputs. The three-order fixture uses 153 steps versus 141 with the transparent functions. Four conversions per order explain the difference. Both report 5056 allocation charge units. This is language accounting only. No elapsed-time or memory speedup is inferred.

The first reference run failed with E2204 because runtime frame setup compared the qualified role to an integer. The VM passed. Frame setup now compares representations after static checking. Regression tests compare both engines at every smaller fuel limit on a task with observable input evaluation. The 0.18 loans image ran and rebuilt byte for byte. The old tool rejected the role image with E3200. Windows binary migration and rollback, existing receipt checks, go vet and go test passed. [VS Code 1.135.0](roles-host.json) exercised the development implementation before final diagnostic wording and package metadata edits. The isolated [extension test](../qa/rolehost.test.js) checks definitions, hover, swap, label order and repair. Both ledger.replenish and a bounded wrap/unwrap identity with a postcondition returned proof_unknown. No Linux or release package claim.

库存量与预留量虽然都按件计数，声明为不同类型后，同名标签下传反变量也会在编译期报错。类型检查从构造完成后开始保护。若一开始就把原始数量交给错误的构造函数，仍须由业务测试发现。
