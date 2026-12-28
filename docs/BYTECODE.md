# EIR 1 and EIB 1

The lowerer maps a checked module to structured JSON with typed slots, module-qualified names, symbols for control flow and byte spans. One return block per function evaluates all postconditions. A short-circuit branch retains its operand on the taken edge and pops on the other edge. A loop tests invariants before the guard. A measure register is reset on entry to each loop, including nested loops re-entered by an outer loop.

Each assembly pass replaces symbolic labels with absolute instruction indices. A five-byte instruction has a one-byte opcode and one little-endian unsigned 32-bit immediate. The latter is a slot, argument count, measure index or jump address, depending on the opcode. Source positions, literals, types, operator names and contract IDs are in a parallel table reconstructed by the loader.

| Opcode | Operation |
|---|---|
| 1 | Charge one semantic tick |
| 2–4 | Load slot, store slot, push typed literal |
| 5–6 | Apply unary or binary primitive |
| 7–9 | Builtin, function call, immutable list construction |
| 10–12 | Branch on false, jump, short-circuit |
| 13–16 | Check requires, ensures, assert, invariant |
| 17–18 | Reset or check a loop measure |
| 19–21 | Save return value, read result, finish frame |
| 22 | Append buffered text |
| 23 | Build a record from N values in source order using the label sequence in the table |
| 24 | Read canonical zero-based field slot N |
| 25 | Consume a record list, group on slot N, invoke the checked initializer and step, and push the resulting state list |
| 26 | Consume one list, map and optionally select in ordinal order, then push one typed list |
| 27 (development) | branchErr consumes IntResult and pushes Int on fallthrough or Text at the failure target |

Both successors of opcode 27 store the payload in the corresponding local slot before evaluating their expression. The join has one value of the common type. The error offset is an absolute instruction index. The loader regenerates it from source.

For opcode 26, the loader reconstructs the qualified mapper and optional predicate from checked source. The EIR collect descriptor is omitted on earlier instructions. The immediate is zero.

For opcode 25, the EIR fold descriptor carries both qualified function names and the zero-based key slot of the state. The input slot can differ from the state slot. The loader reconstructs this descriptor from embedded source. The instruction cannot call a function selected by input data. Existing EIR instructions omit this descriptor and retain their encoding.

Records extend the EIB 1 instruction set as of 0.5. The loader re-derives the field types, label order and slot from source. It rejects altered instructions even when the outer digest was updated. Old opcodes retain their numbers.

EIB layout is the eight bytes 45 49 42 00 01 00 00 00, source byte length (u32 LE), raw source, SHA-256 of compact EIR JSON, one byte length (u32 LE) and instruction stream per function in source order, followed by SHA-256 over all preceding bytes. The artifact carries the entire source, including comments. Distribute it only if the source is safe to share. SHA-256 gives a reproducibility check, without signer identity.

The alpha loader checks size, magic, length, checksum and bounded source, recompiles the embedded program, and requires byte-for-byte agreement before dispatching the validated instructions from the file. No external IR is executable. Revalidation costs startup time and trusts the compiler. A matching image is no evidence of correct lowering. A party able to replace an entire image can also replace its program. Compare a trusted digest before use.

Each frame, statement and expression charges a tick, including repeated guards. Text traversal incurs a supplementary charge per 32 bytes. Calls, text construction, output and collection growth have separate limits. The runtime accounts logical allocations rather than measuring process RSS. The VM and reference interpreter share primitive operations and limits. Differential tests are especially useful for translation errors. The independent finite kernel takes a separate arithmetic path.
