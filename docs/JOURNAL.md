# Cross-module construction contracts • 库存构造契约

A caller must know whether the accepted movement actually represents its input row. This is an opt-in edition 1 workflow. No new keywords, ambient reads, implicit conversions, execution privileges, evidence rules or changes to position-based calls.

## Alternatives and boundary

* Checking only inside classify cannot see a swap at the call site. A signed net check misses adding one to both columns. Parameter labels document intent but accept two raw integers in either slot.
* A new refinement type would need substitution, evidence ownership and rules for casts and nesting. Instead keep the original row available at a pure caller boundary. Use a named postcondition on every returned outcome. Compare both counts, SKU and logical row independently through a read-only projection owned by the role module. No second execution of the constructor.
* The checker rereads bounded text and performs bounded conversions independently of the constructor. It shares split and readInt with the implementation and trusts the observation function. Both checks cost normal steps and allocation. A trap stays a trap. If both policy and data are changed consistently, independent examples and review are still required.

## Protocol

For one-based input row i, SKU|received|shipped has exactly three fields. Reject malformed width at column 0, empty SKU at 1, then validate the received and shipped columns in that order. Per column prefer readInt failure, then negative, then above 999. Errors are `r<i>_c<column>_<code>`, never the raw row. gather preserves the first failing row, without exposing a partial batch. A successful row carries i, the original SKU and the nested nominal counts. Negative daily balances are legal.

A mismatched output or refusal fails the caller postcondition (E2101), never becomes a recoverable data error. The location is the obligation that observed a disagreement, not necessarily the defect. Replacement review checks the caller and project tests separately from finite evidence. The original ledger example remains the unguarded control. The 501 and 41 input claims do not transfer to this project. Full workflow verification stays proof_unknown.

## Dependency evidence for project --replace and review

An unchanged ensures can call an edited private helper through a public predicate. Direct contractEdits misses this case. Comparing the whole library overreports unrelated edits. For each compiled entry, walk resolved function references separately in the baseline and candidate. For each requires or ensures reaching an edited function, report one shortest path from the named obligation to a changed function. Compare declared function bytes and expanded signatures. Include additions and removals. Keep declaration order for clauses and deterministic tie breaking. Retain at most 32 paths per side and give the full affected count. Cycles must terminate. Exclude declaration self-references. Report static possible dependencies even behind short-circuit branches. No inference about actual execution, semantic equivalence or unchanged behavior from the absence of paths. Alias-only edits inside a body and builtin dependencies are outside this comparison. Linked digest remains authoritative for replay.

## Try it / 复现实验

从仓库根目录用已有可信 Go 1.27.5 和 Python 3.12 工具运行。仅在隔离副本内修改。把 posting 中的 classify(received, shipped) 改成 classify(shipped, received) 另存为 trial.eidra，保留原文件。审查应返回 1，位置是 posting.eidra 第 16 行第 13 列。恢复后将 policy 内的上限从 999 降到 998，另存为 strict.eidra。第二次审查会给出未改动契约所依赖的私有函数路径。

```sh
mkdir -p .local
go build -o bin/ ./cmd/...
python3 -I -B qa/journal.py bin
cd examples/journal
../../bin/eidra run desk.eidra --project journal.eidrap --engine ref
../../bin/eidra test journal.eidrap --engine vm
../../bin/eidra review journal.eidrap --replace posting=trial --function desk:crates
../../bin/eidra review journal.eidrap --replace policy=strict --function desk:posting.parse
```

For each compiled entry, read contractDependencies.before and .after in project JSON or under data.evidence.impact.entries in review. Each side has count and paths. Each path has kind, obligation and calls. Rejected entries have no candidate graph. An empty list does not validate a contract. These added fields participate in report digests, so regenerate review reports for this development build. The bytecode format, receipt rules and language version are unchanged.

## Development evidence (0.20.0-dev.1 only, review hashes change with tool version)

Windows and Ubuntu WSL2 x86-64 ran separate builds, the latter under uid 65534 using the locked Linux Go archive verified before extraction, offline compiler and a private temporary build root. These are two OS executions on one laptop. No standalone Linux machine, new packages, signing or release. Native Linux also executed the old 0.19 supply EIB and reproduced the hashes in ROLE-FIELDS.md.

* Both engines agreed on 67 synthetic cases and the example output 5, r2_c2_negative, r1_c3_limit. Swapping quantities, shifting row, misattributing a rejection, adding one to both counts, or tightening the private predicate each failed posting.parse#faithful. The last case traces policy.agrees → policy.expected → policy.issue. The unchanged net in the fourth case would have missed both bad counts. Review verified unchanged workspace bytes. Replacing the postcondition with true left ordinary project tests passing and a visible contract edit. Go tests include a cycle, deleted dependencies, shortest path and 37 affected obligations with 32 retained.
* A matched pair of mistakes survives. Swap the raw counts in counts.classify and swap them back in counts.observe. Project tests pass and the review remains incomplete. The dependency path ends at counts.observe. An owner-local probe in a disposable copy directly unwraps the received count for (9,2) and sees 2 in both engines. Keep the predicate, projections and boundary examples independently reviewable.
* Only crates over 0..999 was enumerated here, under finite-int-bool/1 with independent audit replay. A changed linked source invalidated the old receipt with E4101 despite the scalar target still passing. posting.parse, policy.agrees, load, balance and inbound are proof_unknown. Shared frontend, arithmetic and parsing assumptions remain. No general proof of intent or executable equivalence.
* Review SHA-256 agreed across both builds for the positional swap `60bdb1725ae4ce70ef24406ad6bb60ecc22a6d0074b7abd1e1c52499d4fa24b7`, private threshold `d2b48568ba3c3d7300c44b00ee8320592b8bfc8f12a4a115189a3768d68a137a`, and matched pair `f0eca9cd85c49ec28c3eb46362e872ac90d4ac5141446b0916002d3e0acee197`.
* [VS Code 1.135.0](journal-host.json) exercised the contract files in a private Windows profile via qa/journalhost.py with the installed editor executable. Linux restricted Vim 9.1 refused job_start. The separate qa/journal_editor.py .local/native/bin workflow used real LSP output and Vim quickfix at line 16 column 40, repaired the buffer to identical bytes and rechecked definition in policy.eidra, clean diagnostics and project tests. It does not imply Linux VS Code or an embedded Vim client was tested.
* Negative setup results retained here. Slash-separated error codes trapped E2211. Mounted Linux extraction could not preserve timestamps, and Go ignored a module placed at TMPDIR itself. A separate native temporary workspace with its own tmp subdirectory resolved both. Linux Vim required LF in the final script. Keep the personal local evaluation license.
