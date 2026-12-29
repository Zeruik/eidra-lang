# Recovering at a parameter boundary · 有界调用

A clerk enters a locker size and a number of hours. In 0.17 the ordinary call locker.fee(4, 2) type checks but traps with E2100 at the size declaration for 1..3. Copying both limits into every client lets them drift after a library change. A separate Boolean predicate would require evaluating or binding inputs before calling, and could diverge from the call. Changing ordinary calls to return Result would break existing code. Choose one explicit call form that consults the resolved signature.

## Edition 1 development rule

* admit(-> module.function, arg1, arg2) resolves one visible pure function using the same qualification, alias and access rules as collect. An unqualified local target is allowed. At least one parameter must have an inclusive Int interval. All parameters still require the usual exact static types and arity. The target must return a plain scalar, record or list. Result targets are rejected to prevent confusion between library codes and parameter failures. Int maps to IntResult, other T to Result<T>. A normal function named admit is unaffected.
* Evaluate every argument exactly once, left to right, under the surrounding effect rules. Only after all arguments succeed, visit parameters in declaration order, one fuel tick per visited parameter. First invalid bound returns domain_1 through domain_16 using the one-based parameter position including unbounded slots. No target frame, requires or body runs on rejection. Codes contain no input or parameter name. Renaming a parameter preserves the code, changing argument order may change its meaning. Clients translating codes should do so at the immediate boundary.
* On admission use ordinary invocation including its domain checks and contracts, then wrap the result using existing outcome costs. No exception catching. Argument evaluation traps, nested E2100, requires, ensures, arithmetic and resource traps remain traps. try propagates ordinary refusal through the caller's postconditions. match can recover per request. No rollback of argument effects.
* Contextual syntax adds no keyword. Append one opcode without renumbering old instructions. EIB 1 still carries checked source, with previous programs unchanged. 0.17 cannot read new syntax or images that use it. No new finite witness rule. Calls using admit are outside the supported proof subset and must report proof_unknown. Existing verification of an eligible callee is scoped to its declared domain.

调用者不再复制参数范围。所有实参先按原顺序求值，越界时只返回首个越界参数的序号。旧式直接调用仍严格执行契约。只处理本次调用入口的参数范围，不捕获内部错误，也不扩大权限。

## Locker rental / 寄存柜计费

In examples/locker run

```
eidra test rental.eidrap
eidra build rental.eidrap
eidra run kiosk.eidra --project rental.eidrap --engine ref
eidra run kiosk.eidra --project rental.eidrap --engine vm
```

The kiosk parses synthetic size and hour pairs. ticket.issue uses try on admit(-> locker.fee, size, hours). The fee provider alone declares the size and hour limits. The returned decisions in order are 20, size, hours, 1440, number, columns, 120. Only accepted requests produce a price in cents. The second request violates both intervals. Size wins. The last request still runs.

只修改 locker.eidra 中的 1..24 为 1..12，重新运行。原先 1440 的请求变为 hours。旧测试刻意保留 24 小时边界，应该报错。改回原上限后再测试。价格函数的有限域回执不能覆盖解析器、整个调用链或生成的字节码。

## Reproduction and scope

Run qa/admission.py with the development and 0.17 bin directories from the repository root with a local scratch .local directory. The Python oracle uses a price table for sizes 0..4 and hours 0..25. Both engines agreed on all 130 pairs at each limit. Exactly 36 responses changed on tightening to 12 hours and were restored after reverting. A client with copied old guards passed the first grid then trapped with E2100 at the hours obligation. The direct-call mutation failed at size. Private access, task targets and removed bounds failed at the client. Old checkout bytecode ran and rebuilt identically. Old tools rejected the new program and image.

Only the bounded fee postconditions were checked by finite enumeration (72 input pairs before and 36 after). eidra-audit accepted each corresponding receipt and rejected reuse on the changed source with E4100. Altering only the return factor to 21 produced locker.fee(1, 1) as a counterexample. The linked ticket.issue returned proof_unknown in both CLI and VS Code. The initial test harness used a .json suffix and was rejected by E3100. It now uses the required .receipt.json suffix.

Windows development checks used go vet, go test, a reloaded bytecode image, cutoff fuel comparisons and an isolated VS Code 1.135.0 host. See qa/admit.test.js and [editor observations](admit-host.json). No Linux, upgrade, release archive or SBOM claim for this snapshot. The next design question is how callers should attach semantic names to positional rejections across API reorderings. No claim that the language detects swapped arguments of the same type.
