# Ordered argument labels · 调用参数核名

A baseline order on 9a6966a produced 16 for price.quote(5, 2) and 25 for price.quote(2, 5). Both inputs satisfy the provider's type and interval constraints.

| Option | Protection | Cost |
| --- | --- | --- |
| Nominal Pages and Copies types | Even a variable used in the wrong slot can fail type checking | Requires constructors, conversions and new rules for arithmetic, contracts and alias identity |
| Independent public role tags | Tags can survive a private parameter rename | A second namespace, declaration syntax and a migration rule for tag changes |
| Check existing parameter names in order | Detects moved labelled pairs and provider renames or reordering at the call site | Names become part of the opt-in source interface. A correct label with the wrong value still passes if types match |

Choose the third option. Free reordering by name would require separate source and slot orders for side effects and for admit rejection codes. Type aliases are transparent today. This feature makes no claim about the provenance of an Int.

## Edition 1 development rule

A direct function or task call and the arguments after the target of admit may use name = expression. Either every value argument in that call is labelled or none is. The labels must match the resolved parameter names exactly in declaration order. No sorting, default values, partial application or variable-name inference. A label is a parameter reference, not an assignment. Using = avoids ambiguity with record(field: value). Builtins without source parameter declarations have no labels. An existing user declaration shadowing an extension follows the ordinary source rule. Contextual forms such as match arms and callback selectors do not acquire labels.

Reject mixing at the first change of style, a mismatched or repeated name at the offending label and labels on a builtin at the first label. Arity, visibility, effects, argument types and contract enforcement remain in force. The checked names disappear before lowering. Each argument is evaluated once left to right. admit still numbers all parameter positions from one. Out-of-range direct calls still trap. Old positional programs keep their syntax and image format.

Renaming or reordering a provider can break labelled callers. Recheck actual consumers. Keep public names stable or migrate the callers with the library. A source change invalidates old receipts even when only labels change. There is no added proof rule. A successful label check establishes only a spelling and slot relationship.

示例中整组移动标签与实参会报错。只交换等号右侧的同类型值仍能通过，必须保留独立业务断言。位置调用保持兼容。

## Library fines · 图书逾期计费

From [examples/loans](../examples/loans) with the development tools on PATH:

```sh
eidra run desk.eidra --project library.eidrap --engine ref
eidra run desk.eidra --project library.eidrap --engine vm
eidra test library.eidrap
```

The desk uses `circulation.quote(late = late, count = count)`. Its adapter uses `admit(-> fines.amount, days = late, books = count)`. Both slots accept 1 through 7. The first day is free, then each book costs ten units per day. Expected output is `["80","50","domain_1","0","domain_2"]`.

| Edit | Observed result |
| --- | --- |
| Move the whole pair `books = count` ahead of `days = late` | E1332 at books in circulation |
| Leave only count unlabelled | E1331 at count |
| Give a builtin such as len an argument label | E1333 |
| Reverse the two parameters in fines.amount during project replacement | E1332 in the unchanged labelled client. A positional client still builds |
| Keep the labels but swap only late and count | Builds. The fiveDays assertion fails on both engines |

Two errors can give the same fee yet differ on domain rejection. Swapping just the values gives 50 for (5,2) and domain_1 for (3,8). A positional client against reversed declarations gives 50 and domain_2. The invalid value 8 occurs in different slots. The slot numbers remain tied to the declaration.

## Evidence and limits

Run `python -I -B qa/labels.py bin` from the checkout with a local development build in bin and a writable .local scratch directory. The replay uses temporary copies. It sums individual book-days independently for all 81 combinations from 0 through 8, compares the reference interpreter to a rebuilt VM image, checks project replacement and replays the linked receipt. Removing only the adapter labels preserves execution and invalidates the old source digest (E4101). The finite result covers fines.amount on its 49 input pairs under its stated postcondition. It cannot detect a mistaken choice of arguments. circulation.quote remains proof_unknown.

Windows checks included go vet, the Go suite, admission and bindery replays, identical rebuild of the previous 0.17 stationery image and [VS Code 1.135.0](labels-host.json) using [this extension test](../qa/labelhost.test.js). The host checked parameter navigation, hover, two errors and repair before the builtin arity helper was consolidated. The final CLI and stdio LSP replay checks provider edits, a blocked cross-file rename and a local parameter rename that leaves the caller's same-spelled variable alone. The editor uses resolved open documents only. Recheck the whole project to catch closed or unresolved callers. No new filesystem access. Independent Linux and release-package checks for labels remain pending.
