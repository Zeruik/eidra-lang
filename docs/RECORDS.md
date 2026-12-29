# Structural records · edition 1 · 0.5.0-alpha.1

The adjustments example accepts a signed change but its return type loses the SKU. Parallel arrays in the restock example can drift apart. The new reconciliation example keeps an SKU, a source line and an IntResult in each immutable entry. A second module totals a batch for one SKU and returns a summary. A failed change still carries its identity and reason. No host input or implicit import is added.

## Syntax and type identity

    shape   = "Record" "(" label ":" ( leaf | shape ) { "," label ":" ( leaf | shape ) } ")"
    leaf    = atom | "IntResult"
    literal = "record" "(" label ":" expr { "," label ":" expr } ")"
    access  = primary { "[" expr "]" | "." label }

Record is contextual in type position. The literal requires a first name followed by a colon. Existing calls such as record(x), record() and math.record(x) retain ordinary resolution. A qualified name followed by parentheses is a module call. Access is postfix, binds as tightly as indexing and works on calls, result and indexed lists. Fields are ordinary non-keyword identifiers, case sensitive, 1–24 ASCII bytes. Require 1–8 distinct fields. No defaults, width subtyping, list fields, field assignment, record equality or implicit text conversion. A list may hold records with exactly one common shape. A bare list of IntResult remains unsupported.

Record type equality uses the exact mapping from label to recursively checked field type, independent of spelling order. Canonical type spelling sorts labels by ASCII byte order without spaces, for example Record(change:IntResult,line:Int,sku:Text). The same rule applies to parameters, returns, list items, assignment, push and contracts. Reject duplicate labels (E1120), invalid shape size or label length (E1121), invalid field type (E1313), missing fields or projection on a non-record (E1314), and incompatible shapes (E1301). Empty Record() type is invalid. A result field remains an IntResult until explicitly handled. It does not implicitly skip subsequent fields or propagate out of its function.

## Execution and compatibility

Evaluate each initializer once in written order, including task calls. The first trap aborts construction. Pure functions and contract clauses forbid task calls even inside a record. Store the finished values in canonical label order. Projection reads one slot without reevaluation. Charge one ordinary expression tick per construction and projection, plus 96 allocation units per field after evaluation. List operations retain the established item and allocation bounds. Record output is JSON with canonical keys, including tagged IntResult objects. The plain form uses the same compact JSON. Count serialized record or record-list bytes plus buffered output against 64 KiB before emission.

Append record construction and projection to EIR/EIB 1, retaining all previous opcode numbers, revalidation and unchanged images for old language programs. Older compilers cannot consume record syntax. Only scalar finite policies remain eligible for finite-int-bool/1. Linking, data structure operations, error handling, the compiler and VM have no formal correctness claim.

## Acceptance

Compare the interpreter and a reloaded image against independent expected results for reordered labels, side effects, bad data, zero, nested access through lists, size and allocation limits. Reject invalid schemas across open modules and clear diagnostics after repair. Verify a numeric leaf and exhibit a failing policy mutation. Test earlier programs and images in both native packages.

See [bounded nested records](NESTED.md) for development limits and compatibility.
