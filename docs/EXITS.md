# Checked loop exits · 受检循环退出

A cutting workshop reads lengths in order. Invalid requests should be logged and skipped. The first piece that will not fit ends the current batch. A match inside the material catalogue should end only the search. Flags plus a guard around the remaining body preserve values but still visit later elements, and developers must keep each flag aligned with its loop. Unchecked jumps would avoid the extra visits but allow a failed accounting invariant to disappear. Choose lexical exits with checked boundaries.

* Contextual statements `break;` and `continue;` target the innermost for or while in this function, through any enclosing if. No labels or cross-call jumps. As expression names both words stay legal. E1324 outside a loop. A block cannot have statements following an unconditional transfer (E1302), including both branches transferring. A loop may execute zero times and never supplies definite return by itself.
* Both statements consume one normal statement tick. In for, a continued or stopped row counts as processed. Advance the immutable position once. Continue takes the ordinary next head, even for the last row. Break charges that same head tick and checks the invariants with the new position exactly once, then exits without loading another row. The item is out of scope at the check. The input remains a single immutable snapshot.
* In while, continue goes through the ordinary head, including its invariants, condition and the existing decrease check if entering again. Break checks the invariants once in the current state, without evaluating condition or measure again. A return retains its previous meaning, leaving all loops through function postconditions. A failure discards buffered output.
* The checker rejects mutation and scope violations. Invariants are evaluated at runtime. Both the proof producer and the independent kernel exclude these loops. No new proof profile or effect. Guarded exits participate in review. A change in control flow may alter which checks run.
* No new opcode. Only loops with transfers need additional branch targets. The original edition 1 images must remain loadable. An old loader rechecking new syntax rejects it. No code, source or data is fetched by a loop.

循环中的错误行可以记录后跳过。break 只终止最近一层循环，continue 只跳过当前行。两者均须通过不变量检查。for 中当前行计入已处理数量。while 提前停止时不再求值条件或递减量。返回仍由函数后置条件约束。

## Ordered cutting example · 按单裁料

From examples/cutlist, with the installed CLI on PATH, run

```
eidra test work.eidrap
eidra build work.eidrap
eidra run bench.eidra --project work.eidrap
```

The synthetic cut list reserves 2 units for P and 3 for Q on each cut. With 220 available, orders 1 and 3 use 102 and 98. Rows 2 and 4 report grade and length errors. Order 5 needs 21 and must wait. Its hold counts as a processed row, so 2 cut + 2 bad + 1 hold equals position 5. Do not visit rows 6 or 7.

* Delete the hold update. The exit invariant plan#accounted fails. Removing the bad counter increment fails on continue.
* Replace the break in bench.eidra with continue. Both engines finish with 3 cuts, 3 errors, one hold and 17 left. The counts balance but a later order overtakes row 5. The independent prefix check catches it. The invariant alone cannot establish FIFO behavior.
* Open bench, stock and order in the editor. Jump from order.cost to its definition. Replace the initial cut declaration with break for E1324, or insert an assignment directly after continue for E1302. Undo to recover.

Run qa/exits.py from the package root with .local present and the new then 0.14 bin directories. The check compares 15 capacities against independent prefix sums and compares both engines including diagnostics and execution budgets. order.cost returns proof_unknown. The old project and image checks are in qa/traverse.py.

单件损耗按材料分别为 2 或 3。容量 220 时应裁两件、拒绝两条错误记录，第五行待处理，余料 20。把 break 换成 continue 后，账目仍平衡，却跳过第五行裁了第六件，余料变成 17。独立前缀和对照能检出顺序错误。两种执行器结果相同也不能证明业务规则正确。
