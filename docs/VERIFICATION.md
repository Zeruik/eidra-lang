# What a result means · 核验边界

| Report | Claim |
|---|---|
| checked | Syntax, names, typing and effect checks passed. |
| runtime-checked | An execution returned with its encountered contracts intact. |
| tested | The named examples were executed. |
| counterexample | A concrete input reproduces a failed obligation or arithmetic fault. |
| proof_unknown | Unsupported, inconclusive, empty precondition domain or resource limit. |
| proved-in-subset | Every admissible input of one explicit finite function domain was checked against the stated source obligations and independently replayed. |

The original finite-int-bool/1 rule covers a pure function with at least one postcondition. Parameters must be Bool or explicitly bounded Int. The body is loop-free, without calls, lists, strings, task effects or mutation. Branches, assertions, immutable locals, integer arithmetic and Boolean operations are admitted. Limits are part of the verifier profile. One failing admissible row refutes the conjunction. An empty admissible set gives no success. Preconditions that trap also fail. A report applies to a named function of the exact supplied source. Other functions have no implied guarantee.

The [finite-int-result/1 profile](OUTCOME.md) adds direct tagged returns and restricted postcondition matching for pure IntResult targets. It requires admitted examples of both variants and stores the actual variant and payload for every admitted input. The [finite-consumer/1 rule](CONSUMER.md) also checks a single pure scalar consumer of a verified outcome. Its witness binds the dependency digest and every row projection. Apply the case limit to each domain and the combined work bound in the rule.

The producer computes candidate rows. A separate checker must validate the source, target, rule version, ordering, coverage, admissibility, exact outputs and all obligations again. It must not trust producer statuses. Witnesses are not signatures. Bind them to a trusted copy of the source. Both programs trust the shared parser, static checker, interpretation of the specification, Go toolchain, OS and hardware. They may share design mistakes. The checker itself has no mechanized soundness proof.

There is no claim about compilation correctness, binary equivalence, memory safety of the host, generalized induction, timing, infinite domains, or correctness of the requirements. There is no SMT dependency. A bounded exploration of a larger input space could find a bug but cannot establish this finite rule. Test counts never upgrade a claim.
## Replay protocol

The standalone entry point is `eidra-audit SOURCE.eidra TARGET FILE.receipt.json`. Its only project imports (including transitive imports) are core, safe, witness and kernel. Run `go list -deps ./cmd/eidra-audit` to inspect this boundary. The checker re-parses and checks the supplied source independently. Both checker and producer use the same parser, resolver and type rules.

1. Fix an exact source digest, edition, named function, rule, ordered obligations, and declared domain. Bool enumerates false then true. Int uses the inclusive interval. The rightmost parameter changes fastest. Zero parameters have one tuple. Reject more than 4,096 tuples or more than 1,000,000 units of conservative work (tuple count times one plus all expression and statement nodes).
2. For each tuple evaluate requires in order. A false condition produces the literal string `"-"` and skips the body. Arithmetic traps are failures. A satisfying tuple must reach a return, pass all encountered assertions and satisfy every ensures. The receipt stores the canonical output string. The total number of satisfying tuples must be positive.
3. The candidate generator uses mixed-radix indices, typed slots and the reference evaluator. The kernel uses nested enumeration, names, exact big integers with an Int check after each arithmetic step, and an independent expression and block evaluator. It derives the canonical JSON document from scratch and requires exact byte equality including the final LF. Unknown fields, duplicate keys, alternate whitespace, altered digests and reordered rows fail. This deliberately limits the receipt to one encoding.
4. If the producer encounters a violation it reports a replayable call. The `admissible` count on an interrupted producer report only counts successfully completed rows. A violation is a candidate counterexample until reproduced. A disagreement between the producer and the kernel can never produce a positive result.

The finite argument partitions the function's declared domain into explicit tuples. For each tuple the rule establishes exclusion by a false precondition or success by evaluating the restricted syntax and checking all postconditions. Completeness follows from enumerating the full Cartesian product, subject to correctness of the listed implementation and assumptions. This is decidable source-level checking of finite programs. A richer calculus or a mechanized metatheorem remains future work.

## How a passing contract can miss a bug

Both files in examples/review intentionally carry the same incomplete contract. The baseline maps 9 to 8 while the mutant maps 9 to 7. Both respect the original output range and preserve interior values. An AST check sees the body edit. A finite comparison finds the smallest differing admissible input. The main example adds precise boundary clauses. The regression suite checks that the mutant now fails normalize#above.

```sh
eidra guard examples/review/baseline.eidra examples/review/mutant.eidra
eidra compare examples/review/baseline.eidra examples/review/mutant.eidra --function normalize
eidra verify examples/signal.eidra --function normalize --out signal.receipt.json
eidra-audit examples/signal.eidra normalize signal.receipt.json
```

Guard compares protected typed syntax, with whitespace and ordinary comments removed. It flags changed signatures, preconditions, postconditions, assertions, measures, loop invariants and tests. New declarations are listed. A clean guard does not establish unchanged behavior. Compare requires identical signatures and complete independently replayed tables on both sides. A dash in a difference denotes a precondition exclusion. Both commands use exit 4 for a change that needs review. A human still has to decide which behavior matches the intended requirement.

## [Guarded consumers](GUARDED.md) · development

The development profile finite-guarded/1 requires an admitted early exit and both reached tags. A reached precondition failure is a counterexample.
