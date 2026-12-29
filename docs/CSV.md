# CSV text profile 1 · 内存表格文本

Repeated split loses quoted commas, doubled quotes and multiline fields. A host file reader would introduce paths, encodings and an effect. Use pure, bounded Text transformations. No filesystem, network, locale, Unicode normalization, header inference or spreadsheet evaluation. Existing same-module declarations shadow the new names as with readInt. Existing bytecode is rechecked against its source. No new opcode or witness rule. CSV operations remain outside finite verification.

* csvRows(Text) -> Result<List<Text>> validates the whole document before returning raw logical rows without separators. The empty document has zero rows. LF and CRLF separate records outside quotes. A terminal separator does not add a phantom record. Blank lines represent one empty field. A bare CR outside quotes fails.
* csvFields(Text) -> Result<List<Text>> decodes exactly one raw row, including an empty row. An unquoted line separator fails. Comma separates fields. A quote opens only at field start. Double a quote inside a quoted field. A closing quote must be followed immediately by a delimiter or end. Quoted CR and LF survive unchanged. Preserve whitespace, a leading BOM and every UTF-8 scalar. Ragged rows are legal. Validate shape in the application.
* csvIssue(Text) -> Record(code: Text, field: Int, offset: Int, row: Int) follows csvRows. Return the first offending position. Logical row and field start at one. Offset is the zero-based Unicode scalar position in the original document, counting CR and LF separately. Unclosed quote points to EOF. Success gives an empty code and three zeros. No row contents in errors.
* csvLine(List<Text>) -> Result<Text> quotes every field and doubles every quote without adding a separator. An empty list gives csv_no_fields. Encodings over 65536 bytes give csv_size. Quoting does not neutralize spreadsheet formulas.
* Error codes are csv_quote, csv_unclosed, csv_tail, csv_cr, csv_separator, csv_fields and csv_rows. Maximum 4096 rows and 4096 fields per row. Never expose a partial parse. The original byte, output, allocation and fuel ceilings remain. Exhaustion traps, distinct from ordinary data errors.

读取时区分逻辑记录和物理行。引号内允许逗号和换行，双引号写成两个双引号。错误位置按原文 Unicode 码点计数，行和字段从 1 开始，偏移从 0 开始。调用方决定列数和业务约束。

## Exhibit register / 展品目录

From examples/catalogue run

```
eidra test exhibits.eidrap
eidra build exhibits.eidrap
eidra run catalogue.eidra --project exhibits.eidrap --engine ref
eidra run catalogue.eidra --project exhibits.eidrap --engine vm
```

The register validates CSV syntax across all rows before parsing titles, rooms and years. A later unclosed quote therefore takes priority over an earlier invalid year. Once syntax passes, gather reports the first domain error in input order. Empty input is rejected here by application policy. The exporter checks row identity and returns individually quoted lines.

Reads charge 2 × (1 + floor(bytes / 32)) fuel in addition to normal evaluation. Materialization reserves input bytes plus 96 units per element. Writing charges the same fuel formula per visited field and reserves encoded bytes. The usual result and record charges apply. These are logical budgets, not process memory measurements.

运行 qa/catalogue.py 时依次提供本版和 0.16 的 bin 目录。Python 标准库独立生成并核对 32 条合成数据。交换展厅和标题后，数量仍正确，项目测试会发现字段变化。两种执行器共享 CSV 实现，差分和运行时契约均不构成形式证明。
