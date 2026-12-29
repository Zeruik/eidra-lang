# Typed outcomes · 带类型的结果与错误传播

A room planner needs either an actual reservation or a reason why none exists. A generic Pair<T, Text> would allow an error and a made-up success value together. General polymorphic functions would additionally need type parameter identity, instantiation limits and a calling convention. Instead use a closed, single-payload result with exactly one active branch, extending the existing IntResult convention.

* Result<T> accepts Int, Bool, Text or a legal bounded record, including transparent aliases. Result<Int> is exactly IntResult. Only Result followed by an opening angle in type position is special. A pre-existing alias called Result remains legal. The [batch profile](BATCH.md) also accepts list payloads. No direct result payloads or new result types inside fields or lists. Existing IntResult fields remain legal. Ordinary record limits still apply.
* In functions and tasks returning a result, succeed expression returns a checked success. fail expression returns a Text code matching the same lowercase ASCII grammar as errInt. Invalid codes trap. Ordinary return still takes the exact declared result type.
* try name = expression evaluates one result once. Success binds its exact payload immutably for the rest of this block. Failure returns immediately from this function with the same code, even when the output has a different success type. Later calls, loop heads and statements do not run. Check the enclosing postconditions on all exits. No implicit catching of contract violations, runtime traps or resource exhaustion. Effects already performed are retained on a normal error result, like any other return.
* match still requires exactly two equal-typed arms. Bind the payload only in .ok and Text only in .err. isOk, errorCode and eager valueOr follow the payload type. Existing user functions take priority. Output uses one JSON key, ok or error. Charge 96 logical bytes for the success cell of each non-integer result. Existing IntResult representation and costs are preserved.
* The VM uses existing builtins, tagged branches and the common return path. No new capability. No new witness rule. New statements and non-integer result returns are outside verification and yield proof_unknown. Finite verification remains available only for eligible existing forms. Old images retain their embedded source and instruction digest. Earlier tools reject images using new syntax.

预约成功才有完整的预约记录，失败只携带错误码。try 失败时保留原始错误码，立即经过当前函数的后置条件返回。资源耗尽和契约失败不会转成普通错误。模块别名透明展开。这里只提供受限的结果类型参数。

## Room requests · 会议室预约

From examples/rooms with the 0.16 CLI on PATH run

```
eidra test rooms.eidrap
eidra build rooms.eidrap
eidra run desk.eidra --project rooms.eidrap
```

The four modules quote one request at a time. They do not persist reservations or check conflicts. Each synthetic line is room|first half-hour|number of half-hours|people. The day runs from block 18 through the end of block 35. Output times are minutes after midnight. The seven-line sample accepts Oak from 540 to 600 and Elm from 1050 to 1080. Error priority is shape, room, both time parses in source order, opening bounds, duration, headcount parse and capacity.

```eidra
try room = venue.find(fields[0]);
try slot = times.slot(fields[1], fields[2]);
try people = readInt(fields[3]);
if people < 1 || people > room.seats { fail "capacity"; }
succeed record(room: room, slot: slot, people: people);
```

To reproduce from a package with .local present, run python3 -I -B qa/outcomes.py bin ../old/bin with 0.15 in ../old. The independent table includes 96 numeric boundaries and nine malformed or conflicting cases. The old image test compares contents using the filename each compiler returns. For Ash|x|0|9, exchanging the first two bindings gives syntax instead of room. Both outcomes are well typed and satisfy fits. The project test precedence detects the change. Rejecting room in the outer postcondition separately triggers booking.reserve#fits during propagation.

Open all four documents in VS Code. Follow room in people > room.seats to the try binding. Follow find to the venue module. Replacing the lookup with false reports E1327. A numeric failure code gives E1301 and a Result<Result<Int>> type gives E1325. Restore the original line after each edit.

示例按半小时计时，独立计算每个请求，不保存预约，也不检查请求间的冲突。七条样例中两条成功。把时间解析移到房间查询之前，非法房间和非法时间同时出现时，错误优先级会改变。静态类型与当前后置条件均允许这一变化，项目测试会将它检出。
