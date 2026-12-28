# Exhaustive result expressions · edition 1 / 0.8.0-alpha.1

## Problem and choice

Invoice processing needs to distinguish a valid zero, a malformed quantity and an invalid price. A policy may need to produce a record on either path, preserve the original code, and run an expensive second parse only for a valid quantity. The 0.7 interpreter and VM evaluate function arguments eagerly. Even valueOr(okInt(7), 1 / 0) traps E2201. Reinterpreting valueOr as lazy would change existing output and failure order, and would still lose the error payload.

An early-return operator could forward an error to an enclosing IntResult function. This would complicate postconditions and cannot build a structured rejection in a record-returning function. A pair of named callbacks could return arbitrary types but would need explicit context passing or captured environments. Instead choose an expression with two lexically scoped alternatives. The expression composes inside records, contracts and the existing collect and foldBy callbacks. It introduces no implicit return or exception.

## Source rules fixed before implementation

    choice = "match" "(" expr "," arm "," arm ")"
    arm    = "." ( "ok" | "err" ) "(" name ")" "->" expr

Only an unqualified match with a dot after the first argument separator selects this grammar. Existing names, ordinary match calls, qualified calls and valueOr remain unchanged. Each variant must occur exactly once in either order. E1112 identifies unknown, duplicate, missing or extra alternatives after the marker. Other punctuation errors follow existing syntax diagnostics.

The subject must be IntResult (E1320). Each arm receives one immutable binding. Its type is Int for ok and Text for err. It is in scope only in that expression. Ordinary duplicate-binding and lookup rules apply (E1203, E1205). Siblings may reuse the same spelling, including with different types. Check the subject, then ok, then err even if a branch is statically unreachable. The two arm expressions must have identical types (E1321 at the err expression), including structural record equality. Any existing result type is allowed. There is no implicit conversion, wildcard, unchecked extraction or new type constructor.

Effects follow the enclosing context for all three expressions. Tasks are forbidden in pure functions and contracts even in an unselected arm. At runtime evaluate the subject once. On success bind the integer and evaluate only the ok expression. Otherwise bind the original code and evaluate only the err expression. No caught traps, speculative work or implicit propagation. Normal output buffering, short circuiting, domain checks, postconditions and first-trap order apply. This is expression-level exhaustiveness for IntResult only. It does not require every result in a program to be matched.

## Execution and compatibility

Reserve two ordinary local slots per expression (ok then err) within the existing frame and 256-slot limit. Charge one expression tick plus the subject and selected expression. Payload binding, dispatch and join have no extra ticks. Count all three children toward parser bounds. EIR 1 adds branchErr. EIB 1 appends opcode 27 with an absolute error target. Pop one result. Push an Int on fallthrough or Text on the taken edge. Each successor stores that payload in its own slot and leaves one value at the join. Existing images omit the new instruction. Earlier tools require the earlier source for rollback.

In 0.8 there was no match proof rule. For the 0.9 extension see [bounded outcome replay](OUTCOME.md). Under the original scalar rule the following limits apply. The verifier must return proof_unknown for a function containing a match, including a scalar signature with a matching body. Runtime contract checks, differential tests and independent invoice calculations are separate evidence. The existing independent kernel must still reject unsupported code. No additional file, network or model access.

## Conservative verification boundary in 0.8

Decision for 0.8. A proof extension that evaluates only the selected alternative for each input could silently enlarge the trusted language to include tagged payloads, text operations and task calls. Independent replay does not model those operations. Keep finite-int-bool/1 unchanged. Before enumeration report E4000 and proof_unknown at the first match keyword in source order in the selected declaration. This includes preconditions, postconditions, nested arguments, assertions and unreachable branches. The diagnostic is an explanation, never a proof of failure. No rows are visited, no witness is produced, no receipt is written. The ordinary function name match is unaffected. Existing structural checks and the independent kernel allowlist remain separate defenses.

A different eligible function in the same program can still be checked. Its receipt covers only its own contract and is bound to the full linked source. Editing even an unselected arm invalidates that snapshot. An old scalar receipt cannot authorize a rewritten function with an unreachable match, even if the expected scalar output has not changed.

## Module boundaries and failures

A target called in either arm must be declared in the current unit or a directly imported unit. An unselected arm cannot hide a missing import or a task in a pure context. No dynamic lookup or transitive file access. An IntResult error selects .err and preserves its code. A trap in the subject selects neither arm. A trap in the selected arm aborts the whole computation and discards pending output. An unselected arm never calls a function, checks its preconditions or emits output. The enclosing frame still reserves slots for both binders. Contract and arm failure spans retain their own source positions.

In the four-unit invoice, billing.amount takes the quantity decision before pricing. An invalid quantity takes priority over an invalid unit price. A valid zero still requires a valid price. ledger.add branches to structurally identical summaries with different field orders. Only invoice.main may report rejections through the reject task.

## Acceptance

Compare both arms, nested decisions, same-spelling binders, short circuit, output suppression on failure, stop at every fuel boundary, invalid signatures and scope, direct imports, contract mutants, a separate integer oracle and an actual editor. Preserve 0.7 collect bytecode.
