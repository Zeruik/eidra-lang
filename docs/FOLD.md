# Key-preserving folds · edition 1 · 0.6.0-alpha.1

The 0.5 reconciliation example explicitly asks for A, B and the empty SKU. Appending C|27 leaves C out of that report. Programs could search manually, but had no typed collection operation to discover and summarize arbitrary groups while protecting their identity.

## Static rules

    fold     = "foldBy" "(" "." name "," expr "," functionName "," functionName ")"
    functionName = [ name "." ] name

A leading dot in argument one distinguishes this form from existing calls to functions named foldBy. No keyword is reserved. The source must have type List<R> for a record R. The selected label must exist with scalar type K (Int, Bool or Text). IntResult is excluded so a caller must decide how failures affect grouping. The initializer has signature fn(K) -> S and the step fn(S, R) -> S. State S must be a record containing the same label with exactly type K. Shape comparison ignores field order. The result has type List<S>. Examples use foldBy(.sku, rows, totals.begin, totals.add).

Both functions resolve statically under existing scope and direct import rules. No dynamic dispatch, first-class functions or new file reads. Tasks and tests are forbidden as reducers. The source is evaluated once under the surrounding effect rules. Contracts can use a pure fold. E1314 signals a missing label, E1315 an invalid input or key type, E1316 an invalid reducer signature, E1317 a missing or mistyped state key, E1401 a task reducer. Ordinary name and dependency errors still apply.

## Execution

Visit input rows in order. For a new key call the initializer once, validate its key, then pass that state and the first row to the step. For every later occurrence pass the last state for that key and the row to the step. Validate the key after every step. Emit one final state per distinct key in order of first occurrence, never map iteration order. Equality is exact, including empty text, Unicode spelling and signed integers. There is no sorting or implicit exclusion of invalid rows. IntResult remains ordinary data. An empty input would produce an empty list. This edition has no empty record-list literal.

Each reducer runs its normal domain and contract checks before the fold checks the returned key. A changed key traps E2212 at the selector without printing the key. Abort on the first failure, discarding buffered output. Existing call depth, 4096 item, fuel, allocation and output limits remain. Besides the fold expression and normal evaluations, charge one tick per row and floor(key UTF-8 bytes / 32) each for lookup and each key check. Reserve 192 logical units per new group, covering index and output slot. No repeated immutable list append in the fold.

## Migration and evidence

Use a fresh output name when relinking. EIR and EIB 1 append a fold operation with statically resolved targets. Keep existing opcodes and source resolution. The old tool cannot read this syntax. Preserve 0.5 sources for rollback. No proof rule is added. Check a separate bounded numeric policy and a deliberate mutant. Fold behavior is tested against expected values and an independent grouping oracle. The interpreter, VM and entire pipeline remain unproved.

See [bounded nested records](NESTED.md) for development limits and compatibility.
