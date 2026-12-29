# Checking one library upgrade · development

In examples/parcel run eidra project parcels.eidrap --replace cartons=trial --json.
The old project must pass. The right side names one extra ordinary sibling trial.eidra declaring module cartons. No paths, implicit imports, baseline cache, writes or execution. The manifest still limits the candidate graph. Keep every entry and every other library fixed.

An exported signature snapshot alone misses private dependencies and cannot identify real callers. Instead compare checked declarations by qualified identity and positional types, then re-link each original entry and assemble its proposed image in memory. A removed name, changed arity, exact parameter/return type change or new task requirement can break external callers even if this project's entries compile. A task becoming pure relaxes direct calls. Reordering or renaming parameters can break [labelled callers](LABELS.md) even if the positional types stay identical. Integer intervals affect finite coverage, direct call checks and admission. Neither ranges nor successful compilation establish behavior. Review contracts, re-test and replay evidence against the exact linked source. Even an unchanged digest is no automatic acceptance.

Report all entry outcomes and fail for a rejected caller or newly unreachable library. Invalid replacement dependencies fail before comparison. An API risk alone does not reject compilable projects. Keep behavior unknown even when signatures agree. Visibility is a source rule only. The IDE continues to use open documents and reports direct compiler diagnostics when editing the original library. It never automatically opens trial files.

## Parcel dispatch · 快递装箱

A parcel holds six items. For thirteen items the label printer needs three labels and the picker needs six sheets of padding. Stock independently reports thirteen. The proposed library widens the finite domain from 60 to 90 and reverses the addends. Review a trusted dev build from the repository root with the following commands.

```sh
go build -o .local/bin/ ./cmd/...
python3 -I -B qa/impact.py .local/bin
cd examples/parcel
../../.local/bin/eidra project parcels.eidrap --replace cartons=trial --json
```

For editor acceptance copy the seven example files to .local/impact and set the isolated profile's eidra.executable to the absolute development executable. Use editors/vscode as the extension development path and qa/impact.test.js as the extension test path. Open labels and cartons, then padding. Change fn boxes to task boxes and check E1401 in both consumers. Undo and widen the range. Hover over the call to read 1..90 and go to the declaration.

- Removal of unused spare is reported even though this project compiles. Reordering record fields preserves structural type. Renaming a consumed field rejects only pick. Replacing padding with a constant removes its dependency and changes pick from six to two. The review does not infer behavioral compatibility.
- Changing the division to items / 6 leaves all signatures unchanged. Finite checking finds cartons.boxes(1) and the two project test engines reject the mutant. Only the selected bounded function receives finite evidence. The auditor shares the typed front end. No whole-program or compiler theorem follows.
- The tool reports the base tool version during development. Pin the source revision. No package, new tag, binary signing or vulnerability scan in this experiment.

开发版只读预检会把候选库代入原项目，分别重编译旧入口，不覆盖原文件。报告中的 stale 表示链接源码摘要已变，replay-required 表示仍需校验原回执。编译成功不保证行为一致。若候选库自身无法独立链接，先报告库错误，不生成调用方结论。
