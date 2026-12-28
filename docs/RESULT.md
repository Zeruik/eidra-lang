# IntResult · edition 1 · 0.4.0-alpha.1

A stock adjustment can be zero, positive or negative. An error must survive module calls without consuming an integer or turning a missing quantity into a successful zero. Compare the 0.3 intake that collapses bad data to zero with examples/adjustments, where a valid zero is counted and every rejected row has a reason.

## Semantics

IntResult is contextual in a type position only. It holds exactly one signed Int or one error code. Immutable values may be returned, stored, passed and checked in pure contracts. They are neither scalars nor lists. No implicit conversion, indexing, equality, List<IntResult>, integer range, text coercion or unchecked extraction. E1312 rejects a result where an Int argument or return is required, E1301 other type mismatches, E1308 bad arity. This is a concrete tagged type, with no generics or obligation to use every result.

- okInt(Int) -> IntResult and errInt(Text) -> IntResult construct the alternatives. Codes follow [a-z][a-z0-9_]{0,31}. Invalid programmer-supplied codes trap E2211, without echoing the string.
- readInt(Text) -> IntResult accepts the same canonical decimal Int as parseInt. Empty input gives empty. Malformed spelling gives syntax, including plus, whitespace, leading zeros, negative zero and non-ASCII digits. After validating the complete spelling, a number outside signed 64-bit range gives overflow. Charge floor(bytes / 32) additional fuel. No allocation of a result list. The original parseInt behavior and costs are unchanged.
- isOk(IntResult) -> Bool tests the tag. errorCode(IntResult) -> Text returns the code or an empty string for success. valueOr(IntResult, Int) -> Int returns the integer or the explicit fallback. Both arguments are evaluated once, left to right, even for success. Use a branch for conditional work.
- CLI JSON reports type IntResult and exactly one of {"ok":0} or {"error":"empty"} as the value. Plain output uses ok(0) or error(empty). A returned error is data with exit 0. Contract and resource failures remain traps.
- The six pure operations use existing EIR/EIB 1 builtin dispatch with internal names inaccessible in source. Visible user functions and tasks take precedence, including effect checks. Qualified calls are unchanged. Old tools reject new programs. No new effects, imports or host reads. The checker for finite-int-bool/1 excludes results, parsing and calls. Test only the separate bounded policy exhaustively.

## Acceptance

The reference evaluator and a freshly decoded VM image must agree on outputs, costs, errors and locations. Check both integer endpoints, malformed overlong input, code bounds, eager fallback, resource limits, typed parameters and returns, legacy identifiers, effects, editor diagnosis and repair, old artifacts and receipts. Deliberately break the policy and produce a concrete witness.
