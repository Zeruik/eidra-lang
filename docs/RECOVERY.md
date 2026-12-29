# Positioned CSV and recoverable validation / 可恢复校验

Encoding errors into delimited Text would lose type checking and require escaping. Changing every Result error to a record would break try and old consumers. Instead keep the existing error channel for document failure and use a typed list of decisions for business rules. No new effect, file reader, implicit dependency, opcode or proof rule.

csvTable(Text) returns Result<List<Record(end: Int, field: Int, offset: Int, row: Int, value: Text)>> in source order. The type is structural. The ordinary shadowing rule applies. The [CSV profile](CSV.md) applies before any cell escapes. First reject malformed syntax with the existing code and csvIssue position. Only then reject more than 4096 total cells with csv_cells. That limit has no effect on csvRows or csvFields. Empty document yields zero cells. Blank row yields one empty cell.

Row and field are one-based. [offset, end) counts original Unicode scalars including raw quotes and doubled escapes, excluding delimiters. CRLF counts twice. The decoded value preserves embedded line breaks. Missing trailing fields can be marked by the previous end. No repeated prefix scans. Charge three passes of 1 + floor(bytes / 32), one tick per materialized cell, input bytes plus 96 units per list slot and per record field, and the normal result charge. Allocation, output or fuel exhaustion remains a trap.

The stationery project uses the same code, field, offset, row shape as csvIssue. A nonempty code rejects one row. Valid rows keep their ordinal and an empty code. Reject width first, then empty item, integer syntax, range and duplicates. Only previously accepted exact names reserve a key. No normalization. First error per row, continue in order. Limit this small quadratic duplicate check to 64 rows. No recovery across malformed quotes. Decisions omit original text.

表格先整体校验语法，再逐行处理业务错误。记录与列从 1 开始，原文偏移从 0 开始。引号内换行不增加逻辑行号。无法可靠恢复的文档错误通过 try 上抛，合法记录的错误由调用方显式处理。

## Try it / 复现

From examples/stationery run

```
eidra test orders.eidrap
eidra build orders.eidrap
eidra run orders.eidra --project orders.eidrap --engine ref
eidra run orders.eidra --project orders.eidrap --engine vm
```

In orders.eidra change 夹,x to 夹,1. The next 夹 becomes the duplicate. The original test expects recovery, so undo the edit before rerunning it. To reuse the helpers, include table.eidra as an explicit project library and import table. The declarations are transparent. Constructing a matching record manually does not authenticate an origin. Only apply table.starts to cells returned by csvTable. For document syntax errors call csvIssue on the same input. It does not report the total cell cap. Inspect reduced decisions for large inputs because returning all cells as JSON can hit the existing output budget.

The stock checker enforces a runtime span precondition and an ordinal postcondition. The interpreter and VM share CSV code. Run qa/recovery.py with current and 0.16 bin directories for an independent Python check of spans and decisions. The linked intake.review remains proof_unknown.
