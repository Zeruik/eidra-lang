# Release gates · 发布关卡

0.20.0-alpha.1 integrates [typed inventory and caller contracts](PREVIEW-020.md). Require both packaged projects, negative controls, previous bytecode, migration, editor operation, reproducible builds, SBOM checks and anonymous downloads.

0.19.0-alpha.1 combines [stock and invoices](PREVIEW-019.md). Check the installed five-module project in both engines and VS Code, rejected rebuild, previous loans image, receipt replay and rollback. Require reproducible binaries, embedded and companion inventories and actual download checks.

0.18.0-alpha.1 integrates [admission and ordered labels](PREVIEW-018.md). Check the exact installed archives on both platforms using the guide before publication. Archive checks, dependency review and each external and embedded SBOM must refer to the same source and hashes.

0.17.0-alpha.1 combines [CSV](CSV.md), [recovery](RECOVERY.md) and the [order workshop](WORKSHOP.md). For one integrated preview, run qa/catalogue.py, qa/recovery.py and qa/workshop.py with new then 0.16 bin directories on both platforms. Run qa/installed.py and qa/migration.py (old then new). Use fresh editor profiles for the three corresponding .test.js scripts. Check both erroneous and repaired outputs. Preserve proof_unknown. The [dev.2 package evidence](RECOVERY-CHECKS.md) predates the workshop. It cannot certify an archive containing these new files. Final package manifests, dependency and privacy checks, license, SBOM, native Linux replay of this workshop, tag source and anonymous release downloads must match that exact candidate.

0.16 combines [typed outcomes](TYPED-RESULTS.md) and [batch validation](BATCH.md). Run qa/outcomes.py and qa/batch.py with new then 0.15 bin directories, qa/migration.py in reverse order. Check the two editor scripts in isolated profiles. Prior development evidence covers an earlier snapshot.

0.15 combines [traversal](TRAVERSAL.md) with [checked exits](EXITS.md). Run qa/traverse.py and qa/exits.py with new then 0.14 bin directories. Run qa/migration.py in reverse order. Exercise qa/exits.test.js in a fresh profile. Keep the development evidence separate.

0.14.0-alpha.1 requires qa/aliases.py and qa/nested.py against 0.13, plus qa/migration.py in old-to-new order. Verify a fresh editor profile with qa/aliases.test.js. See [aliases](ALIASES.md) and [nested records](NESTED.md).

0.13.0-alpha.1 的新增门槛见 [REVIEW.md](REVIEW.md)、qa/review.py、qa/loom.py 和 qa/impact.py。版本切换必须检验 0.12 的四类证书和跨版本工程字节码。每次候选需记录完整源码清单、依赖锁和许可、构建选项、双平台验收、发布物 SHA-256、已知限制、可重现命令和远端确认结果。

先审查输入和产物，再分别以全新路径安装。启动、check、compile、run、verify、独立复核、负例、资源耗尽、恢复、升级、回退和卸载都需要从安装后的入口测试。保留目录中的非项目文件。不得默认添加 PATH、开机服务、系统级关联或联网更新。未知完整性、未授权签名和疑似账户不一致均停止发布。

原始任务文档、本地用户路径、环境变量、机器信息、私有日志、工作副本缓存与认证材料不进入公开包。待检验的公开目的地为 Zeruik/eidra-lang。实际状态见 STATUS。

## Portable setup · 便携安装

Verify the archive SHA-256 against a trusted copy of SHA256SUMS. Extract into a fresh user-owned folder and run the README commands there. Windows uses ZIP and Linux uses tar.gz. No PATH, startup or association changes. Use a separate folder per version, test before switching shortcuts, retain the previous folder for rollback, and remove only unchanged files listed in MANIFEST.sha256 plus that manifest to uninstall. Keep your own sources and changed files.

先核对压缩包摘要，再解压至全新用户目录，按 README 运行。每个版本独立目录，验收后切换，回退时重新使用旧目录。卸载前保留新增或修改过的文件。首版没有自动更新和数字签名。在干净提交上运行 tools/reproduce.py，比较两处构建结果后由 tools/package.py 核对输入并生成双平台归档、清单和组件级 SBOM。

## Candidate 0.1.1-alpha.1

The instructions above describe the preserved first alpha. For the candidate use [the side-by-side migration and build checklist](UPGRADE.md). Require a clean reviewed commit, trusted toolchain, unchanged prior archives, rechecked checksums and licenses, evidence for both OS targets, and a separate distribution directory. Keep publication, account coordination and signing separate. This build neither publishes nor signs.
