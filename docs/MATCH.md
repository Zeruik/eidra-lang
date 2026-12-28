# Exhaustive result expressions · edition 1 development draft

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

No new proof rule. The verifier must return proof_unknown for a function containing a match, including a scalar signature with a matching body. Runtime contract checks, differential tests and independent invoice calculations are separate evidence. The existing independent kernel must still reject unsupported code. No additional file, network or model access.

## Acceptance

Compare both arms, nested decisions, same-spelling binders, short circuit, output suppression on failure, stop at every fuel boundary, invalid signatures and scope, direct imports, contract mutants, a separate integer oracle and an actual editor. Preserve 0.7 collect bytecode. Keep this as a development branch until distribution gates and independent native package checks are complete.
