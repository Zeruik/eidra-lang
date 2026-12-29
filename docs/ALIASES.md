# Module type aliases · design

Repeated nested field lists make it easy to edit the item returned by a library but miss its consumers. Nominal types could distinguish two structurally identical costs but would change assignment, callbacks and image semantics. Choose transparent, acyclic aliases. Each declaration has a qualified source identity for diagnostics and navigation. Type checking, effects, contracts, IR and runtime values use the fully expanded type. No conversion or extra allocation occurs.

Inside module m, write type Local = Record(...); or export type Item = Local; anywhere among functions. Names start with an ASCII capital, excluding Record and IntResult. Existing variables and functions named type and export remain legal. Types and values are separate namespaces. Only local aliases resolve unqualified. Outside the declaring module use m.Item and directly import m in the linked unit. No wildcard lookup or transitive visibility. Two exported Item declarations require a qualifier. A private alias can occur in a public signature and its structure remains visible. The visibility rule grants no security. Flattened sources retain qualification and privacy but have no file import boundary.

All existing legal types are eligible, including lists. Expansion preserves the restrictions on list elements, record fields and integer intervals. Reject duplicate declarations, unused cycles and any path longer than 16 aliases, including cached tails. The 256 declaration limit includes aliases. Record depth three and sixteen expanded fields still apply. Retain canonical structural signatures and report exported aliases separately. Changes to linked source invalidate prior receipts even when expanded types match. No new proof rule. Old programs retain their bytecode. Older tools cannot consume new alias declarations or images containing them.

## Gallery · 画展装框

From examples/gallery with the installed tool on PATH, run

```
eidra project gallery.eidrap
eidra build gallery.eidrap
eidra test gallery.eidrap
eidra run catalog.eidra --project gallery.eidrap
```

Open all four source buffers in VS Code. Follow artwork.Item and mount.Item to different definitions. Replace mount.Item with Item for ambiguity (E1215), or mount.Margin for private access (E1212). Undo to recover. Linked declarations require direct imports (E1602). Cycles fail with E1213 and excessive chains with E1214. The declaration diff tracks public expanded types under /type. Equivalent expansions can leave this diff empty while a linked source change still invalidates evidence.

画芯和装框成品各自声明 Item。使用限定名区分声明，展开后按结构判断类型。限定名不提供数据隔离。三层记录、展开后总计十六个字段、每条路径最多十六个别名。两个作品分别需要 1134 和 1120 毫米框条。把周长公式中的高改成宽，类型检查仍可通过，两种执行器都应报告 mount.frame#perimeter。

Run qa/aliases.py with the new and 0.13 bin directories from the package root with .local present. It compares an independent calculation, reference execution and reloaded VM output. Only mount.edge has 3,000 independently replayed finite inputs here. mount.frame returns proof_unknown. The full program and toolchain are unproved.
