# Ordinal collections · edition 1

## Decision before implementation

The stocktake program needs a special first line and a copying push loop before foldBy. Replaying blocks of A|1, B|-2, A|bad, C|51 on the 0.6 VM charges 7,932,128 units at 384 lines and traps E2002 at push at 512. A filtered report also needs a typed empty collection. Three approaches were considered.

* Reuse a buffer behind push. Aliases must retain the prior value. Preserving the observable budget and failure point leaves this program stuck. Repricing push changes existing source and bytecode behavior.
* Stream decoding into foldBy. A reducer failure on line one could hide a later decoding fault. The typed intermediate would be unavailable for a separate rejection report.
* Adopt an explicit bounded collection expression. One reservation covers the maximum output. The caller can inspect, reuse, filter or group the immutable result. Processing finishes before a surrounding fold starts. Existing push is unchanged.

## Syntax and static rules

    collectExpr = "collect" "(" "->" target "," expr [ "," "->" target ] ")"
    target = [ name "." ] name

Only the initial arrow selects this syntax. A normal call to collect remains valid. Given List<T>, the first target must be a pure fn(Int, T) -> U. T and U are existing list elements (Int, Bool, Text or records, including IntResult fields). The optional second target is a pure fn(Int, U) -> Bool. Result is List<U> even if no element survives. E1318 rejects non-list input including Text. E1319 rejects invalid signatures or result shapes. Tasks as targets give E1401. Both references follow the existing static function and direct import rules. There are no closures or dynamic imports. Source expression effects follow the enclosing context.

## Operational contract

Evaluate the list exactly once. Reserve 96 logical units per input element before any callback, even for rejected rows. Visit in input order, charging one extra tick before each mapper. Pass a **one-based source ordinal** and the original item. This is a line number, so the list index is ordinal minus one. If present, the predicate sees the same ordinal and the mapped value immediately afterwards. Retain that value exactly when the predicate succeeds with true. Never renumber within this operation. Another collect starts new ordinals. Store original line numbers explicitly for later stages.

Normal parameter domains and contracts apply independently on each call. The first trap aborts the expression and buffered output. A false predicate cannot suppress a mapper failure. IntResult errors remain data unless explicitly filtered. An empty list calls neither target. All existing depth, fuel, output, item (4096) and allocation limits remain. No new authority. An outer fold over an empty result runs no reducers. EIR and EIB 1 append collect with statically bound targets. Earlier images keep their encoding. Keep the previous sources and images for rollback as earlier tools cannot parse the arrow form.

## Comparison protocol

Run EIDRA_BENCH=1 with GOMAXPROCS=1 and go test -count=1 -v ./internal/vm -run TestCollectionBenchmark. Use one build, identical linked stocktake inputs and summaries, changing only row construction. Compare both engines against expected totals before timing. Exclude linking, compilation and process launch. Two warmups then 32 alternating pairs per successful size and engine, nearest-rank median and p95. Keep failures as capacity observations only. Adoption requires correct matching results through 360 lines, lower logical charge at 256 and 360, and correct 512 and 1024 line runs without increasing limits. Report timing regressions too. No claim about RSS, unmeasured workloads or automatic push optimization.

Only separately eligible scalar policies can receive finite certificates. Collection semantics, contracts on records, the compiler and the VM have execution evidence only.

See [bounded nested records](NESTED.md) for development limits and compatibility.
