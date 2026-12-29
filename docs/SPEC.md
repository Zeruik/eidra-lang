# Eidra core · edition 1

[Finite role selectors](FINITE-SELECTOR.md) specifies one receipt rule for the generic subset in dev.2. Previous general limitations continue outside that subset.

[Role postconditions](ROLE-LAWS.md) amend only the equality rule in generic ensures in this development tree.

[Static role instances](ROLE-INSTANCES.md) defines per-entry propagation and its dev.3 limit.

[One opaque role parameter](ROLE-PARAMETER.md) specifies the development-only function binder, inference and representation.

[Direct role lists](ROLE-LISTS.md) extend eligible elements in the development tree. Prior list restrictions describe the earlier tools.

[Role-bearing records](ROLE-FIELDS.md) extend permitted field types in 0.20. Earlier role restrictions apply to the releases documented below.

Edition 1 behavior including exhaustive result matching in 0.8. Published 0.7 excludes the match form. A source file starts with `edition 1;`. An implementation must reject unknown editions. Versioning of the tool, IR, artifact and witness is separate. Examples use UTF-8 files with the .eidra suffix.

The [finite consumer profile](CONSUMER.md) adds evidence for a restricted class of ordinary match expressions in 0.10. Runtime behavior, editions, type and effect rules remain unchanged.

## Grammar

```ebnf
file    = "edition" "1" ";" { function | "module" name "{" { function | alias } "}" | test }
function= ("fn" | "task") name "(" [ param { "," param } ] ")" "->" type
          { ("requires" | "ensures") clause } block
param   = name ":" type [ "in" integer ".." integer ]
alias   = [ "export" ] "type" name "=" ( type | "distinct" "Int" ) ";"
named   = [ name "." ] name
type    = leaf | shape | named | list | "Result" "<" ( atom | shape | named | list ) ">"
list    = "List" "<" ( atom | shape | named ) ">"
leaf    = atom | "IntResult"
shape   = "Record" "(" name ":" ( leaf | shape | named ) { "," name ":" ( leaf | shape | named ) } ")"
atom    = "Int" | "Bool" | "Text"
test    = "test" name block
clause  = name ":" expr ";"
block   = "{" { stmt } "}"
stmt    = ("let" | "var") name [ ":" type ] "=" expr ";"
        | "set" name "=" expr ";" | "assert" clause
        | "return" expr ";" | "show" expr ";"
        | "try" name "=" expr ";" | ( "succeed" | "fail" ) expr ";"
        | "if" expr block [ "else" block ]
        | "for" name [ "," name ] "in" expr { "invariant" clause } block
        | ( "break" | "continue" ) ";"
        | "while" expr { "invariant" clause } [ "decreases" expr ";" ] block
expr    = prefix { operator prefix }
prefix  = ("!" | "-") prefix | primary { "[" expr "]" | "." name }
primary = decimal | text | "true" | "false" | name | "result"
        | "match" "(" expr "," arm "," arm ")"
        | "gather" "(" "->" functionName "," expr ")"
        | "collect" "(" "->" functionName "," expr [ "," "->" functionName ] ")"
        | "foldBy" "(" "." name "," expr "," functionName "," functionName ")"
        | "record" "(" name ":" expr { "," name ":" expr } ")"
        | ( "wrap" | "unwrap" ) "(" "->" named "," expr ")"
        | "admit" "(" "->" functionName "," arguments ")"
        | functionName "(" [ arguments ] ")"
        | "[" expr { "," expr } "]" | "(" expr ")"
arguments = expr { "," expr } | name "=" expr { "," name "=" expr }
arm     = "." ( "ok" | "err" ) "(" name ")" "->" expr
functionName = [ name "." ] name
```

See [distinct integer roles](ROLES.md) for owner-only conversions and [checked classification](ROLE-RESULTS.md) for Result payloads and admission in the development frontend.

Development calls may use [ordered labels](LABELS.md) on every argument of a declared function or task. Match each label against its declaration slot. [Admission](ADMIT.md) accepts the same convention after the target. Builtins remain positional.

Only ASCII letters and underscore start an identifier. Decimal digits may follow. Reserved words are the grammar keywords and primitive type names. A double slash begins a line comment. Space, tab, LF and CR are separators. Text literals use double quotes and escapes for quote, backslash, n, t and r. Use literal UTF-8 for other scalars. Invalid UTF-8, embedded control characters in literals and unrecognized escapes are errors. Spans use zero-based UTF-8 byte offsets with an exclusive end. Human coordinates start at 1. LSP ranges use zero-based UTF-16 code units.

Operators from tightest to loosest are indexing, unary, `* / %`, `+ -`, `< <= > >=`, `== !=`, `&&`, `||`. Binary operations group left. Evaluation is left to right with short circuit on logical operators. Integer division truncates toward zero and the remainder follows the dividend. Overflow, division by zero and out-of-range access trap. The minimum integer divided by -1 traps and its remainder modulo -1 is zero. Signed literals range from -9223372036854775808 through 9223372036854775807. No floating point, null, implicit casts, exceptions or locale-sensitive comparisons.

Text equality compares the unchanged UTF-8 sequence. Concatenation uses +. Indexing and len count Unicode scalars, starting at zero. Indexing text returns a single-scalar Text. Lists are immutable and homogeneous, with scalar or record elements. len counts elements. text converts a scalar to Text. push returns a new list. Equality is defined for matching scalar types only.

See [Text fields](FIELDS.md) for split and parseInt, including name resolution and budget charges.

See [IntResult](RESULT.md) for checked integer results, error codes and explicit fallback evaluation.

See [Structural records](RECORDS.md) for type identity, evaluation order, projection, limits and list semantics. Record, record and IntResult are contextual and remain available as identifiers.

See [Exhaustive results](MATCH.md) for arm typing, scope, effects, evaluation order and 0.7 compatibility.

See [Ordinal collections](COLLECT.md) for collect, one-based source ordinals, typed mapping, selection and budget charges. List indexing remains zero-based.

See [Key-preserving folds](FOLD.md) for foldBy, pure reducers, key preservation checks and deterministic order. The form is contextual and requires a leading dot before the key label.

## Names and effects

See [typed outcomes](TYPED-RESULTS.md) for the result type restrictions and contextual statements from 0.16. See [batch outcomes](BATCH.md) for ordered gather and list payloads. The contextual for statement follows [snapshot traversal](TRAVERSAL.md) and [checked loop exits](EXITS.md) from 0.15. See [module aliases](ALIASES.md) for expansion and visibility rules. Restrictions on list elements and fields apply after expansion. Declarations are available throughout their module. Qualified calls use module.function. A module's unqualified calls resolve locally. Modules have no loading behavior. Parameters and let bindings are immutable. Assignment is explicit with set. Inner blocks cannot shadow a visible variable. Each function returns on every path. Tests run in isolation without return. An entry is an argument-free top-level main. A pure fn cannot call tasks or use show. A task may call pure functions or other tasks and emit text. No other host effect exists. A failed request discards buffered output.

## Contracts

A parameter interval is inclusive, nonempty and limited to Int. Every call first checks the declared domains, then requires in source order. Each expression is evaluated exactly once per appearance. Postconditions can refer to the original parameters and result. Clauses see no local declarations from the body. Assertions run at their statement. Invariants run before the first guard and on every back edge before the guard. A decreases term must be a nonnegative Int at each entered iteration and strictly smaller than at the previous entered iteration. A return exits nested blocks and proceeds to postconditions. All contract expressions must be pure. Each explicit clause name is unique within its function or test. Obligation names use the qualified declaration and local clause ID.

See [verification](VERIFICATION.md) for the finite proof fragment. Runtime checking stays enabled on all paths.

## Source composition

[link/1](LINK.md) accepts explicit imports at the project boundary. Edition 1 execution and EIB 1 consume the generated single-file snapshot.

## [Guarded consumers](GUARDED.md) · development

The guarded profile changes finite admission only. Edition 1 and EIB 1 stay unchanged.

## Project source units

[Project 1](PROJECTS.md) extends link headers only. The edition 1 execution grammar is unchanged.

See [bounded nested records](NESTED.md) for development limits and compatibility.

## Development · CSV profile 1

[CSV text profile](CSV.md) defines the original four pure, shadowable extensions and limits. Edition 1 and the existing bytecode layout are unchanged. No filesystem capability or proof profile is added. See [positioned cells](RECOVERY.md) for the csvTable extension and total cell bound.

## Development · bounded calls

See [parameter admission](ADMIT.md) for the contextual admit expression, evaluation order, strict traps, argument numbering, static restrictions and backward compatibility. No extension of the finite certificate profiles.
