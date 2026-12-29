# Independent examples in migration review

Decision. Run a caller-owned table of expectations against both graphs alongside the existing finite and project-test layers. A new executable oracle module could share the very private helper being changed. Inferring examples from postconditions would inherit their omissions. Fixed examples instead require an independent human or external calculation and cover only their listed calls.

Use review with --cases and pipe UTF-8 bytes on stdin. No path resolution or code in the table. The first line is space separated, oracle/1 ENTRY:TARGET FUNCTION PARAM... in declaration order. Each following line has tab-separated ID, one literal per argument, expected literal and a short requirement. IDs are unique Eidra names. Literals are canonical signed decimal Int, true/false or double-quoted Text in canonical Go Quote spelling. Only pure non-generic top-level functions with exact parameter names and scalar signatures qualify. A requirement links intent to a call by declaration, without establishing reachability or provenance.

Limit input to 16 KiB and 32 rows. Each engine gets one million steps per graph for the entire table, with normal per-call allocation limits. Stop that engine on resource exhaustion and mark remaining calls unrun. A known failure takes precedence over incomplete evidence. A mismatch points to the observed entry declaration. Runtime violations keep their own source. Bind exact table bytes, source snapshots, values, diagnostics and budgets into the review digest. Keep v1 receipts unchanged and replay the freshly issued baseline receipt on the candidate independently of the expectations.

For a completed selector proof report exclusions by first false requires in declaration order. An interrupted search shows visited rows only, with no extrapolation. The kernel checks a finite representative source table. It does not certify these examples, the linked application, business identity, VM or compiler. Equal inputs and mistakes in the expectations can hide changes. Behavior equivalence and contract implication remain unknown.

## Replay the discrepancy / 复核入库差异

Run from the repository root with the development bin directory built and an existing .local scratch directory. Choose an unused output directory. Only run trusted sources. The CLI executes project tests and oracle calls, and its JSON contains the supplied values and requirement text.

```sh
mkdir .local/reports
python3 -I -B qa/evidence.py bin .local/reports
```

The driver copies only the five synthetic units, manifest and table to scratch space. It checks the table independently using arithmetic, creates temporary replacement libraries, checks exact digest replays and saves normal.json, wrong.json, weakened.json and private.json. The original files remain untouched. With an explicit sibling trial.eidra in a scratch copy of examples/receiving, use this direct command in a shell with byte redirection.

```sh
eidra review receiving.eidrap --replace policy=trial --function desk:policy.reconcile --cases --json < desk.cases > result.json
```

Omit --json for terminal output. Add --expect followed by the original reportSha256 to repeat the same run. A matching digest never overrides failure. Exit 0 means only the requested checks passed, 1 means rejection or digest mismatch, 2 means invalid input, and 3 means incomplete. CRLF and LF both parse but change the input digest. Keep an independently trusted digest. The report is unsigned.

| Replacement in policy | Finite selector | Project tests | Caller example |
| --- | --- | --- | --- |
| Identical | 24 admitted out of 32 | pass | 1 |
| Change `if locked` to `if locked && isOk(patch)` | row 6 violates keep | pass | E2101 at policy line 10 |
| Also replace `result == base` with `result == result` | 24 admitted out of 32 | pass | E3105 at desk line 3, cartons_high |
| Return older in private select | row 3 violates revise | fail | applyUpdate stops at revise |

The first three rows use report(2, 501, 3, 4, true). A locked delivery keeps three cards and two cartons, ignoring the replacement. The business answer is one. For lockedCards the revised card count is invalid and should likewise be ignored. With a weak contract both engines instead return inserts_low. A different mutation returning older with a weakened revise clause still passes equalDelta because both snapshots have the same difference. Counting successful examples cannot certify the choice of snapshot.

The 32 rows are two positions from ok(0), ok(1), error(a), error(b) and one Boolean. Eight locked rows with a failed base are excluded by ready. These are representatives, not 32 orders. On the broken guard the sixth row is policy.reconcile(ok(0), error(a), true). No total exclusions are inferred from that prefix. The whole intake.balance remains proof_unknown. The source kernel shares the typed frontend. The two executors share primitive operations.

The helper fingerprint covers its declaration. Receipt replay covers the linked source. Even a space in the helper can reject replay with E4101 when only the source digest changed. A failed derivation or changed rows instead produce E4100 in these variants. No external receipt is loaded by review. Use eidra-audit with retained linked source for a separately saved receipt.

在 VS Code 开发扩展中打开原始 desk.eidra，再打开报告 JSON，执行 `eidra.showReview` 对应的审查命令。对照业务说明、期望值、两种执行结果和回执状态。弱化契约后两个错误各出现两次，指向观察入口第 3 行。该位置不代表缺陷根因。只有已打开且摘要唯一匹配的源文件会显示历史标记，编辑后标记清除。报告不会触发文件加载或执行。普通项目测试没有覆盖冻结后的无效修订，独立预期补足了这两项。有限回执只对应指定源码和选择器规则，无法保证业务规范本身正确。
