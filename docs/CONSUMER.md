# Finite consumers · finite-consumer/1

## Problem and alternatives

A deposit decision can pass every contract while a downstream review queue silently drops late returns. Counting successful payouts cannot detect the error. Proving the leaf alone leaves the consumer unchecked.

1. Inline the body into the caller. This duplicates computation, loses the independently inspectable mapping between the two domains and tempts an implementation to treat a failed nested precondition as a caller exclusion.
2. Reconstruct the leaf's complete outcome table and join caller inputs to its rows by the resolved arguments. This exposes permutations, projection and repeated selection without accepting imported certificates on trust. Choose this approach. The reference path still executes the actual call.

## Admission fixed before implementation

A bounded pure Bool or Int function with scalar preconditions and postconditions has exactly one statement, returning a match of a direct call to one eligible finite-int-result/1 leaf. Each argument names a caller parameter. Subsets, reordering and repetition are allowed. Both arms use the existing finite scalar grammar, with literal error-code comparisons only in the error arm. There is no nested match, mutation, recursion, task, hidden import, new syntax or effect. Both variants must occur among admitted caller rows even when the leaf already covered both.

Each table has at most 4096 rows. Charge the leaf's static visit bound for its complete table and again at every caller row, together with the caller's own bound. Reject over one million visits. The two scope checks are separate. Unsupported syntax or a failed leaf proof gives proof_unknown at the call, with guidance to verify the leaf. A false caller precondition alone excludes the caller row. A reached domain violation, rejected nested precondition, trap or failed caller postcondition gives a caller counterexample. No witness for unknowns or failures.

## Evidence and migration

Keep eidra.receipt/1 and append an optional dependency with the resolved leaf key, canonical leaf receipt SHA-256 over the same linked source, and a zero-based leaf row number per caller row (-1 only for an excluded caller input). The producer enumerates caller inputs with the reference interpreter. The independent auditor recursively enumerates and retains typed leaf values, then indexes them from its named environment, without reading submitted indices, calling the interpreter or trusting external files. Require byte equality. Existing profiles omit this field and retain their original bytes. A dependency edit invalidates the whole evidence even if the consumer maps changed values to the same answer.

Edition 1 and EIB 1 are unchanged. Older auditors must reject this new rule. No general theorem about modules, the rest of the program, the shared typed front end, execution engines or binary follows.
