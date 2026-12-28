# Bounded outcome replay · finite-int-result/1

## Decision and counterexample

In 0.8 the invoice program can certify a scalar quantity check yet still return the wrong reason when two validations fail. For reusable-cup deposits, an empty late return must be refused as empty before considering age. Moving the age check first can leave every successful refund unchanged. The 0.8 CLI reports E4000 before visiting any row of deposit.refund.

One design proves two helper functions, a numerical calculation and a decision flag. Neither receipt binds the caller's chosen variant to its exact code. Another would add arbitrary result parameters, text operations and nested decisions to the kernel. That would require new finite text domains and independently specified string semantics. Instead replay one bounded function's actual return tag and payload and evaluate its own postconditions. No new execution syntax or effect authority.

## Eligibility fixed before implementation

A pure named function returns IntResult and takes only bounded Int and Bool parameters. At least one ensures clause is required. Each ensures must be a top-level match(result, .ok(n) -> P, .err(c) -> Q), in either source order. P and Q use the original finite scalar grammar with their scoped binders. The only Text operation is equality or inequality between the error binder and a literal valid error code, in either operand order. Codes match [a-z][a-z0-9_]{0,31}. Ordinary requires, assert, immutable scalar let, if and return remain. Each return directly calls the resolved builtin okInt with a finite integer expression or errInt with a valid literal code. User functions shadowing these names do not qualify. No other calls, nested decisions, mutable state, lists, records, unrestricted text or task effects. Both arms and every statement are checked before execution, including dead paths.

The finite-int-bool/1 profile remains unchanged. Scalar functions containing match continue to yield proof_unknown. Receipts use eidra.receipt/1 with a distinct rule and the complete source digest. Existing source, budgets, old receipts and EIB 1 execution are unchanged. Earlier auditors must reject the new rule.

## Coverage and trust

In the same lexicographic enumeration as scalar replay, each input has exactly one canonical row. A false precondition yields a dash. Admitted inputs produce ok(decimal) or error(code). There must be at least one admitted success and one admitted failure. Excluded cases never count towards either. This coverage requirement does not promise reachability of every source branch or every possible code. A failed assertion, trap or false postcondition on an eligible input yields a counterexample. Incomplete coverage, unsupported syntax, work limits or a disagreement with the auditor produce proof_unknown and no receipt. The caps remain 4096 inputs and one million syntax-node visits by static upper bound.

The producer uses the reference evaluator. The independent kernel rechecks eligibility, recursively enumerates, evaluates checked arithmetic using big integers and reconstructs the canonical tagged table directly. They share a typed front end and wire format. No proof is transferred to callers, parsing, foldBy, code generation, binaries or the VM.

The deposit fixture covers 33 day values, 21 counts and two damage flags. Its precondition excludes day −1. Of 1386 rows, 42 are excluded, 620 pay a refund, 64 are empty, 40 late and 620 damaged. The independently calculated priority mutant first differs at deposit.refund(31, 0, false).
