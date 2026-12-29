# Checked classification · 可恢复的金额分类

A caller receives two amounts in cents. A negative amount must be rejected without terminating the next invoice. An accepted credit cannot be used as a price. Returning a plain integer after checking would discard this distinction.

| Boundary | Useful for | Deferred work |
| --- | --- | --- |
| Result of a role | Single validated factory with a specific failure and a typed success | Chosen here |
| Role in a record | Storing a complete invoice | Layout, projections, nested shapes and external rendering |
| List of roles | Batches of one kind | Element layout, mapper types, key semantics and rendering |

## Rule for edition 1 development

Allow a single distinct integer as the success type of Result, including transparent aliases. Result of an alias resolves to the same qualified payload. No implicit coercion to IntResult or to another role. Only the defining module may wrap or unwrap the underlying integer. Any module can forward an existing value via succeed, or provide a failure without a value. A successful try or match binds exactly the declared role. valueOr requires a matching fallback and still evaluates it eagerly. A failing try returns the original error before later statements. Ordinary contracts still trap.

admit may now call a bounded pure constructor returning a role. It rejects out-of-domain arguments before entering the constructor. Targets already returning a result remain forbidden. Lists, records, gather, nested results and public main output cannot contain a role result. No new permissions, effects, opcodes or proof rules. Keep the distinction through checking and API comparison. Lower a checked Result of a role to IntResult for the existing VM and use the same representation for the reference interpreter. This includes failures, admission and propagation. Runtime representation does not confer authority. Earlier images are unchanged. Earlier tools cannot consume new syntax.

A role cannot certify its own source data. Interchanging raw inputs before classification can still compile. A finite receipt for a separate scalar calculation covers only that calculation, and must be replayed against the exact linked source.

## Invoice replay

In [examples/invoicing](../examples/invoicing) run `eidra test bills.eidrap` and `eidra run counter.eidra --project bills.eidrap --engine ref`. Switch to vm to compare. The successful string gives the remaining cents and the number of started hundred-cent blocks. The first invalid field wins. In the coupon path domain_1 refers to the sole parameter of amounts.voucher.

| Total | Coupon | Expected |
| --- | --- | --- |
| 350 | 75 | 275/3 |
| -1 | bad | negative_price |
| 80 | 81 | excess_credit |
| 500 | 201 | domain_1 |
| 200 | 200 | 0/0 |

The previous development frontend rejected the price signature with E1325. The Windows replay now returns these five values in 312 steps on each engine. The language allocation charge is 9678. Run `python -I -B qa/invoicing.py bin` from the checkout with a writable .local directory and freshly built tools in bin. The script tests 204 pairs using an independent range count, reloaded images and the reference interpreter. Swapping the inputs before validation still type checks and fails invoices#standard. Preserve the separate 180-case stock test with `qa/roles.py bin OLD_BIN` using the trusted 0.18 bin path.

Replacing price with a factory returning Result of Credit changes the API and rejects the unchanged caller at billing. Reducing the maximum price to 300 keeps signatures identical but changes the first row and invalidates the old receipt with E4101. The auditor accepts the replacement receipt. Only packs has a finite result here, over 501 values in 0..500 for upper and lower bounds. The price, discount and invoice functions report proof_unknown. The shared typed frontend, compiler, VM and full invoice are outside that proof.

In [VS Code](bill-host.json) open billing and amounts. Follow the Credit declaration and the binding introduced by try. The [host test](../qa/billhost.test.js) swaps the values after classification, then attempts to wrap in billing. The latter diagnostic initially covered only the module prefix. It now highlights the qualified type. Both errors clear after repair.

在账单程序中，价格工厂负责校验原价，优惠券由有界构造函数处理。成功值保留独立类型，失败按调用顺序传递。输入的原始文本如果在分类前就放错位置，仍须由业务测试发现。仅对独立的百单位计数函数做了有限域回放。

## Development evidence · 08397ba

[Native Linux run 52447117555](https://github.com/Zeruik/eidra-lang/actions/runs/52447117555) used the 372-file archive of 08397ba6760b6bb706545d13115778aa0874c653 (tar.gz SHA-256 a5ff204743c645ccd5ae5f8ae6c64a35b76ee46edcf2c94648393a6a37507e43). A temporary read-only workflow checked that archive, pinned Go 1.27.5 and the 0.18 Linux distribution before use. The Go suite, native build and both business replays passed on Ubuntu 22.04. Local WSL could not mount its virtual disk. Windows separately passed vet, Go tests, both business replays, 81 loans cases and VS Code 1.135.0. The initial receipt script used an invalid .json suffix and was corrected to .receipt.json.

Run `python -I -B qa/role_receipts.py BIN OLD_BIN` with development and 0.18 tools. The separate Windows check compared two standalone packs receipts byte for byte and ran both auditors. The old receipt is rejected on the full linked program even though packs is unchanged. This script was added after the Linux run. No Linux GUI or final package acceptance is claimed for this checkpoint.
