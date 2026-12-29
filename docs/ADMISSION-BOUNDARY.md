# Admission boundaries · 装订订单

In examples/bindery run

```text
eidra test books.eidrap
eidra build books.eidrap
eidra run counter.eidra --project books.eidrap --engine ref
eidra run counter.eidra --project books.eidrap --engine vm
```

Each request prints pages then copies. These labels come from task arguments, before any parameter interval is tested. The first request violates both bounds, so the caller prints 1 pages. The other decisions are 2 16, 3 copies and 4 75. The two admitted requests reach the accepted marker. Total 91. The order module translates rejection through try. Only the caller knows what a parameter position means.

参数求值和区间检查分开进行。即使首个实参已经越界，后续实参的除零仍会中断执行。成功完成的普通拒绝保留之前的输出。遇到运行时陷阱，执行器会丢弃缓冲输出，不能从空输出推断实参没有求值。

## Choosing a boundary

Use admit when the declared integer intervals are the exact recoverable boundary. Use an explicit Result function for business policy, custom error codes or different precedence. A direct call remains strict. A positional domain code is ordinary data with no source location or provenance tag. Translate it close to the signature. Reordering equal-typed parameters can change its meaning without a type error. The caller must not interpret arbitrary propagated Text codes as authenticated failures.

The test-only manual implementation receives each argument once, checks pages and copies in order, then calls the same strict provider. Its validity depends on keeping those copied bounds current. For the 98 input pairs from 0..13 pages and 0..6 copies, 60 accepted requests cost 1710 in total. Both implementations matched a separate Python table of traces and totals with both executors. Deliberately evaluating the pages argument twice preserved the total and added 98 trace lines. Agreement concerns these observable results, not instruction or allocation counts across implementations.

## Where to look

| Event | Observed outcome |
| --- | --- |
| Invalid parameter interval at admission | domain_1 or domain_2, skip the body, still check the caller's return contract |
| Wrong argument type after changing the provider | E1301 at the caller expression, clears when the provider is restored |
| Later argument divides by zero | E2201 at the failing expression even if the first argument was outside its domain |
| Direct out-of-range or nested strict call | E2100 at the corresponding parameter declaration |
| Violated requires or ensures | E2101 at the failing clause, including the caller postcondition on a propagated rejection |
| Same finite rows but revised postcondition text | E4101 for the old receipt differing only in the digest, then successful independent verification of a fresh receipt |

Project and explicit link diagnostics now include unitSha256 when that unit exists in the supplied sources. Check the digest before applying byte coordinates to a file. Recheck dependencies separately. The unit digest is not a graph identity. A saved EIB refers to its embedded linked source, so line numbers can differ. The tests compare the marked expression and source digest rather than assuming a file map inside EIB. CLI lines and scalar columns start at 1. Span bytes and LSP UTF-16 positions start at 0. A CRLF edit containing 🌠本 exercises the distinction.

## Evidence

Run python3 -I -B qa/bindery.py BIN with an existing .local scratch directory. BIN must contain eidra and eidra-audit. Windows passed go vet, go test and the independent script. A test originally called an effectful task in a pure test context and correctly failed E1401. Project tests now use the pure provider. The outside script exercises the task. The initial stale-receipt expectation E4100 was wrong for identical rows. The auditor specifically classified the digest-only difference as E4101. A changed input domain in the locker example still produces E4100.

The finite checker and auditor cover the selected price.quote over 60 admissible inputs. order.submit remains proof_unknown. Trace tests do not prove all callers, implementations or binaries. No release package was made for this checkpoint.

[Linux baseline](https://github.com/Zeruik/eidra-lang/actions/runs/52442500518) compiled 39bbdb7 using Go 1.27.5 on Ubuntu 22.04. It checked the locker grid, 0.17 image, stdio protocols and VS Code 1.151.1. [Linux boundary replay](https://github.com/Zeruik/eidra-lang/actions/runs/52443052234) compiled 1844143 and checked the new example, nine fault locations, real stdio LSP edits and receipt invalidation. The latter run did not repeat the GUI checks.
