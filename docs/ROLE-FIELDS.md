# Edition 1 draft • preserving roles in batches

A warehouse transfer has two counts of the same unit. Passing parallel lists loses row alignment. A direct List<Role> keeps only one column. Generic containers would require substitution, constraints and new interface rules. Choose structural records with nominal leaves. They preserve row alignment and reuse Result, gather, traversal and aggregation without new syntax or dispatch.

* A record field may contain a distinct integer R. Its identity is the defining module and declaration name after alias expansion. Field order remains irrelevant to shape equality. The existing bounds of 8 direct fields, 3 levels and 16 expanded fields remain. No bare List<R>, Result<R> field, generic functions or role grouping keys.
* Projection preserves R. An exported alias can transport a private leaf but does not grant permission to name, wrap or unwrap it. Only the owner can classify or project to Int. A role anywhere in the main return type is rejected. Module visibility is a source rule, not isolation.
* Compare unlowered shapes for calls and API replacement. Diagnose the first mismatched role in canonical field order through equal constructors. Failures from gather keep their original order and reason. Existing effect, step and allocation rules apply.
* After checking, erase role leaves recursively to Int, including both result and list envelopes. Preserve IntResult for Result<R>. No new opcode or format. Older tools may reject new sources embedded in images. Old programs keep their previous layout.
* This adds no proof rules. Typed rows do not validate the business meaning of raw input, guarantee behavioral equivalence, or prove the compiler. Unsupported verification returns proof_unknown. No extra file access.

## 库存流水 / Reproduction

从项目根目录构建，使用已有可信本地工具链。在 examples/ledger 中运行以下两种执行方式。flow 独占入库与出库的分类和拆解，lines 把两种数量保留在同一条商品记录里，batch 逐行检查并按货号求净值，desk 处理错误。输入为合成数据，程序没有新增文件读取能力。

```sh
go build -o bin/ ./cmd/...
mkdir -p .local
python3 -I -B qa/ledger.py bin
python3 -I -B qa/ledger_compat.py "$OLD_019_BIN" bin
python3 -I -B qa/ledgerhost.py "$VSCODE_EXECUTABLE"
cd examples/ledger
../../bin/eidra build ledger.eidrap --json
../../bin/eidra run desk.eidra --project ledger.eidrap --engine ref --json
../../bin/eidra run desk.eidra --project ledger.eidrap --engine vm --json
```

Use a fresh private workspace for the extension test. The host runner creates its own profile and refuses an existing profile. Open lines.eidra and flow.eidra together for navigation. In the final record of parse, replace the movement value with `record(received: movement.shipped, shipped: movement.received)`. E1301 marks the enclosing record and identifies value.movement.received. Undo to recover.

## Windows development evidence

* Base 7fc73ea, development 0.20.0-dev.1. Go vet and all Go packages passed. Role-field tests cover collection, grouping with role-bearing state, bytecode round-trip, all earlier fuel cutoffs for the grouping example, private leaves, distinct owners, main output, depth and forbidden keys. Nested result mismatch points to value.ok[].row.n.
* [VS Code 1.135.0](ledger-host.json) observed missing provider, recovery, hover and definition, swapped-field error and repair, and unknown verification. The host used the original Windows text files. CLI evidence below uses LF checkout bytes.
* 38 generated batches compared with independent arithmetic and error priority. The reference interpreter and separately built VM image agreed including steps and allocation charge. Example output is ["5","-7","negative"]. Replacing the public Line with a reversed shape changes the parse return type and fails at batch with value.received. Removing the Movement export produces E1212.
* Swap raw values before classify and the API still checks. The first two outputs become -5 and 7. Both engines fail ledger#tea. Behavior remains unknown and the prior receipt fails E4101 because linked source changed. Only shortage over -20..20 was checked by finite-int-bool/1 and independently replayed by eidra-audit (41 inputs, shared typed frontend). flow.classify, lines.parse, batch.load and report returned proof_unknown.
* 0.19 and development supply EIB SHA-256 both `792ece133e9472831ebd31f5efc7ea2e393cc4c62dea1453add11011fc5edb85`. Both ran the old image identically. Ledger EIB SHA-256 in two fresh LF roots `8e549cbe69a0bbdc536d1d0cde2c0d020259535122d7deee9bb822a31d061bc0`. Initial mixed line endings gave `f642ebb3300de12f62d7089e33a625ec7bc460434f8873876335365a1397e1af`. Source bytes matter. 0.19 rejects ledger source with E1313 and its image with E3200.

仅为个人本地评估开发检查点。未验独立 Linux 与发行包，未发布。字段身份无法纠正分类前的业务输入错误，有限验证不涵盖整个程序、编译器或运行时。
