# Batch outcomes · 整批校验

A freight manifest is useful only when every carton passes validation. List<Result<T>> would permit partial success and force callers to decide what to do with incomplete rows. Choose Result<List<T>> with ordered, fail-fast mapping. Keep ordinary for and match for clients that need every rejection.

* A result may carry any existing List<T>, where T is scalar or a bounded record. Transparent aliases may name either the list or its item. No nested lists, result elements or direct result payloads. Result<Int> remains IntResult.
* gather(-> module.decode, rows) evaluates rows once. Only the arrow form is contextual. The visible mapper must be a pure fn (Int, A) -> Result<B> for List<A> input and legal list element B. IntResult means Result<Int>. No predicate. An ordinary function named gather still works.
* Visit in order, giving the same **one-based** ordinal as collect. Return the first normal error code unchanged and do not invoke later mappers. A success contains exactly one payload per input, even for an empty input. No partial list escapes. A mapper contract violation or resource limit remains a trap. Input evaluation follows ordinary effects. There is no rollback of effects or budgets. try then propagates the first error through the caller's postconditions.
* At most 4,096 items. Reserve 96 logical bytes per input before visiting any row, even on rejection. Charge a tick per visited item, normal call and mapper charges and a 96-byte success cell for the final list. Check the 64 KiB encoded output budget including JSON punctuation, escaping and buffered output before expanding a repeated list into one JSON value.
* The IR records the operation on its collection plan. Old instruction streams omit the flag. Earlier loaders recheck embedded source and reject unfamiliar syntax. No new proof rule. Verification of this operation or a list result is proof_unknown. Runtime checks and comparisons are separate evidence.

货单要求每行都合格。按原顺序逐行处理，编号从 1 起。首次失败只返回该错误，后续行不再求值。空输入成功返回空列表。需要完整错误清单时用 for 逐条匹配。已发生的输入效果和资源消耗不会回滚。

## Freight example · 货单

From examples/freight with 0.16 on PATH, run

```
eidra test freight.eidrap
eidra build freight.eidrap
eidra run dock.eidra --project freight.eidrap
```

carton.decode reads SKU|grams. manifest.load validates every row before checking total capacity, then tariff.cents uses try to reuse the list through a different result type. For INK 500 g, PAD 501 g and INK 999 g the 2,000 g limit is exact and the price is 165 cents. Duplicate identifiers keep their positions. A syntax error on a later row takes priority over total capacity. On a bad row, no later decoder runs. Change sku: parts[0] in carton.eidra to sku: "INK". The fee and completeness check still pass. The identity test fails.

In VS Code open carton and manifest. Jump from carton.decode to the mapper and from the loop source to try boxes. Substituting load for carton.decode produces E1328. Using 7 as input yields E1318. Nested results yield E1325. Undo each change before the next. Run python3 -I -B qa/batch.py bin ../old/bin in the package root with .local present and 0.15 in ../old. The independent table checks 100 pairs. The Go suite covers failure before a later trap, empty input, item count, allocation, exact encoded output and fuel limits.

三个箱子合计 2,000 克，运费 165 分。先校验每行，再检查总重量。将所有货号误写为 INK 时，重量和费用仍对，只有核对货号的测试能发现这项错误。该对照不证明整个程序正确。
