# Positioned CSV development evidence

Source `ddfa87fbd4c5ef8995d684ca36698f39d63d812f`, 0.17.0-dev.2. Preserves 58431e2 and 5241b46. The public baseline is 0.16.0-alpha.1 at 1b531f2. See [reproduction steps](RECOVERY.md) and [editor checks](recovery-host.json).

## A rejected row must not reserve an item

The first name contains an astral character and a quoted newline. The next quantity error is on logical row 2, field 2, scalar offset 12. Row 3 corrects it. Removing the accepted-only check keeps eight decisions but falsely marks row 3 duplicate. Both engines failed the repaired assertion. Changing the original quantity to 1 instead makes row 3 a real duplicate on both engines. A malformed later quote aborts the whole document, without a partial report.

qa/recovery.py constructs the raw spans of 24 independently quoted fields and checks 12 decisions, including missing, extra, repeated and canonically distinct names. Tested 64 repeated and 64 distinct names and rejection at 65. qa/catalogue.py checks 32 prior rows. The IDE and CLI both diagnose substitution of csvRows for csvTable as E1301. VS Code 1.135.0 verified completion, cross-file definitions, hover and diagnostic recovery with development and packaged tools on Windows. The IDE test checks editing, not a second runtime.

## Package checks

* Windows amd64 ZIP SHA-256 `242f9d473a84459d983b79385216dbe456888fa693ed18553207411246cdff0c`
* Linux amd64 tar.gz SHA-256 `68568de73e3406762f55ccc44c9e74522a5b91e379c17d517379e5ca97734363`
* [Native Linux job](https://github.com/Zeruik/eidra-lang/actions/runs/52438816999) at temporary CI commit `2af7c32ff94e7e9642d063b8f8e40f5298aa8941`. Anonymous retrieval of the staged Linux package matched. Linux checked manifests, rebuilt and compared both binaries, ran Go tests and both application checks plus qa/installed.py and qa/migration.py. Windows also passed go vet and the same tests. Portable installation and switching use local archives. CI fetched its pinned toolchain and old package before testing. No claim of network isolation.
* Verified old-image execution, failed probe rollback, wrong digest refusal, successful upgrade and uninstall. Windows additionally ran and identically rebuilt the dev.1 catalogue bytecode. Independent source roots produced matching binaries and archives. Matched 313 tracked files to both packages, checked manifests, license, notices, artwork and privacy patterns. Three compressed debug matches disappeared after decompression. Four CycloneDX 1.5 documents passed local validation with negative controls. No new dependencies. No vulnerability-scan claim.

## Limits and corrections

The first sample supplied a Cell predicate where collect expected the mapped Int (E1319). Corrected the predicate. The first Go expectation used JSON for IntResult.String and the local fixture generator initially assumed the host encoding. Corrected both test setups. Fuel cutoffs, allocation exhaustion, 4096/4097 total cells and syntax-before-cell-limit were checked. Runtime agreement shares the parser and primitives. intake.review remains proof_unknown.

Development only. The flat API exposes raw cell contents to its caller. The sample exports only codes and coordinates. Document syntax positions require csvIssue separately. The example bounds duplicate checking at 64 rows and deliberately reports only one issue per row. Before an integrated preview, assess multi-error reporting and traceability for document failures, repeat release-level checks on final tagged source and anonymous release assets. Personal local evaluation license unchanged.
