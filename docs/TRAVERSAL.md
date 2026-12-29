# Snapshot traversal · 有界快照遍历

Decision for 0.15 development. Ledger, invoice and replenishment all maintain an index just to consume a list. A polymorphic fold with an accumulator works for pure totals, but would need new control and effect rules for returning from the enclosing function or showing a rejected row. Choose a statement with lexical bindings. Keep collect for pure transformations and while for dynamic work queues.

    for item [, position] in expression
    invariant id: predicate;
    { statements }

The keyword is contextual in statement position. Zero or more named invariants. Evaluate the list expression once using ordinary effect checks, before either binding exists. Only List<T> qualifies. Text is not a list. Visit the original immutable values in order, even if the body replaces the source variable. No deep copy. Each loop consumes three function slots for snapshot, index and element. The optional immutable Int position counts completed iterations from zero. At each head charge one step, then check invariants in order with the position visible, including at exhaustion (also for empty input). The immutable element exists only in the body. Ordinary duplicate and shadowing checks apply. Neither binding escapes. A return exits immediately through the enclosing postconditions without another head check. A traversal alone never establishes definite return. No explicit decreases on for. See [checked loop exits](EXITS.md) for break and continue. Bounded visits do not guarantee body termination or sufficient fuel.

The reference engine walks saved values directly. The compiler emits existing EIR/EIB slot, length, indexing, arithmetic and control instructions. Old sources and images remain supported, including identifiers named for. Older tools reject new syntax when rechecking embedded source. No new effect or proof rule. A traversal in the checked body is unsupported (proof_unknown). Invariants here are runtime checks. No guarantee for complete programs or compiler correctness.

遍历开始时只求值一次。循环体内替换原列表不改变这次遍历。位置表示已完成的次数，末尾也检查不变量，空列表检查一次。元素仅在循环体中可见。提前返回仍须满足函数后置条件。

## Dispatch board · 分区邮费

From examples/dispatchboard use the installed CLI.

```
eidra test dispatch.eidrap
eidra build dispatch.eidrap
eidra run board.eidra --project dispatch.eidrap
```

Rows 3, 4 and 5 report weight, zone and oversize respectively. The other three cost 1,160 cents. In board.eidra remove the increment by changing accepted + 1 to accepted + 0. Both engines fail main#accounted at the next head. Open all three buffers in VS Code. Jump from the argument of postage.quote to the parcel binding. Changing parcels.manifest() to 123 yields E1323. Assigning to row yields E1303. Using parcel in the head invariant yields E1205.

From a clean package with .local present run python3 -I -B qa/traverse.py bin ../old/bin with 0.14 in ../old. It compares the two engines, a hand-written 0.14 cursor loop and a direct rate table. The 27-case matrix checks three zones and nine weights, including boundary values. This is differential testing. postage.quote returns proof_unknown.

分区邮费示例按表中首个匹配的上限计费，重量无效优先于未知分区。外层按行累计，内层命中即返回。修改遍历输入后，审查工具同时复核受影响的不变量和循环体断言。位置与元素不可赋值，编辑器支持跳回绑定位置。
