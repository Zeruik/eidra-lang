# Bounded structural records · draft

Timetables need two stops with the same labels, independent parse outcomes and a derived duration. Flat prefixed fields duplicate every consumer and lose the stop as a reusable value. Nominal declarations would require module identities and new export rules. Choose recursive structural equality on the existing immutable Record syntax. No new names, I/O, mutability or effects.

Allow up to three record levels including the root, at most eight labels per level and sixteen field occurrences in the entire expanded type, including parent links and repeated subshapes. Lists may contain these records, but fields cannot contain lists. Sort fields independently at each level. Label order in source controls evaluation, including exceptions and effects. Only after evaluating each literal are its slots stored in canonical order. A label is local to one shape. Chained projections use the immediate receiver. Width and leaf types must match exactly. Group keys remain top-level scalars.

Old flat programs and EIB 1 encodings stay unchanged. Older tools reject new source and derived images. The existing checked field and record instructions suffice. Count all nested storage at construction and bound serialized output. No record theorem is introduced. Runtime contracts and tests cover concrete cases. The kernel may check a separately selected scalar function within a declared finite domain. Unsupported targets stay proof_unknown.

The timetable uses canonical decimal minutes since midnight. An earlier arrival is the following day and equal times mean zero minutes. Each endpoint retains its own error. In the duration, departure errors take precedence. Only synthetic schedules are used.

## Try the timetable

In examples/timetable run the development binary with the commands below. Link to an unused output name.

    eidra build schedule.eidrap
    eidra test schedule.eidrap --engine ref
    eidra test schedule.eidrap --engine vm
    eidra run board.eidra --project schedule.eidrap
    eidra link board.eidra --project schedule.eidrap --out day.eidra
    eidra verify day.eidra --function clock.remaining --out day.receipt.json
    eidra-audit day.eidra clock.remaining day.receipt.json
    eidra verify day.eidra --function route.trip

The last command returns proof_unknown. Only clock.remaining was exhaustively checked here, on 0 through 1439. Its range also applies at runtime. A wrong origin violates route.trip#ordered. Two simultaneous failures retain both time results. See qa/nested.py for the independent modulo-1440 calculation, archived bytecode comparison and endpoint mutation. Use the new bin directory first and the trusted 0.13 bin directory second. For [editor acceptance](nested-host.json) copy the timetable fixtures into .local/nested and launch the isolated VS Code extension host with qa/nested.test.js.

每个记录最多八个字段。根记录算第一层，最深三层。完整类型展开后合计最多十六个字段，重复使用同一子结构也分别计数。超过深度或总数返回 E1322。记录内不能存放列表，分组仍只接受顶层标量键。示例只使用合成时刻，跨午夜为 17 分钟，同日为 30 分钟。独立检查的有限结果不覆盖完整行程、编译器或虚拟机。
