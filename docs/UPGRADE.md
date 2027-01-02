# Portable migration · 0.22.0-alpha.1

Personal local evaluation only. Keep 0.21 for rollback. Its checker supports generic declarations but rejects role equality in postconditions and images embedding it. Retain both executables and the exact linked snapshot. Retain old sources for rollback. The candidate keeps edition 1, EIR 1, EIB 1 and finite-int-bool/1 unchanged. The new finite-role-selector/1 rule is accepted only by the 0.22 auditor in this pair. Preserve the linked source alongside each receipt. The command `eidra inspect old.eib --json` validates an image and reports its digest and declaration count without running main. The loader still rechecks the embedded source. A valid image can fail at runtime or have a false contract.

## Side-by-side upgrade

1. Check both archives against trusted hashes and verify the files listed by each MANIFEST.sha256. Unpack each archive into its own folder named exactly 0.21.0-alpha.1 or 0.22.0-alpha.1 under a private, user-owned installation root. Keep application data and the probe in a separate workspace. Do not run untrusted source. The helper uses the chosen EIB as an actual smoke test.
2. From the workspace compile a small, trusted edition 1 program using the old executable. Use a relative path such as probe.eib. Keep its expected output. For the first switch create a plain ASCII file named active under the installation root containing the old version. Only one process may change this selection at a time.
3. Run the reviewed Python 3.12 helper with the installation root, target version, trusted SHA-256 of the target CLI executable, and relative probe path. Use the digest from the already validated manifest. For example, in a shell with these two variables set:

```sh
python3 -I -B "$ROOT/0.22.0-alpha.1/tools/switch_version.py" "$ROOT" 0.22.0-alpha.1 "$CLI_SHA256" probe.eib
"$ROOT/$(cat "$ROOT/active")/bin/eidra" run probe.eib
```

Keep ROOT absolute and run from the probe workspace. Confirm the printed status and the active file. A missing script can also exit 2 without switching.

在探针工作目录运行，ROOT 使用绝对路径。升级和回退均调用 0.22 安装目录中的脚本。核对输出状态及 active 文件。脚本路径错误也可能返回 2，不能仅凭退出码认定已回退。

Use the same helper with the old version and its own digest to roll back. A hash or version mismatch refuses activation. A failing compatibility probe restores the prior selection. Exits 0, 1 and 2 respectively denote active, rejected and restored for a completed switch operation. Python argument validation or OS errors can also produce nonzero codes. Read the status and confirm the selection. This local marker only affects clients that resolve it. It does not change PATH, VS Code settings or running processes.

The marker replacement is atomic on a compatible local filesystem. The entire operation is not crash-atomic. If interrupted between activation and the final probe, use the previously verified executable directly and restore the old marker. The helper assumes exclusive control of the two directories. Do not use shared writable paths. It cannot establish publisher identity, verify signatures, sandbox hostile files, or migrate a future incompatible format.

## Reproduction

Use a clean committed candidate checkout with the SHA-256-verified Go 1.27.5 archive from toolchains.lock.json in a project-local tool directory. Use private caches and temp paths. Run `python3 -I -B tools/reproduce.py` with that go first on the process PATH. Requires Git and Python 3.12. The script builds sequentially with one Go worker, no cgo, no proxy or automatic toolchain download. It compares the working checkout and a Git archive of its commit, then builds the packages twice and compares hashes. The toolchain and build cache are shared. This does not certify independent bootstrap or compiler correctness. Keep Python and zlib versions fixed for byte-identical compression.

The output is .local/release-0.22.0-alpha.1 with SHA256SUMS, reproduction.json and two archives with companion CycloneDX files. SHA256SUMS covers all four files. The embedded inventories bind the application hashes, original evaluation license and source revision. The companion inventories also bind the enclosing archive digest. The packager consumes all four binary hashes from the reproduction process before writing archives. This guards against stale binaries with identical version strings. It assumes trusted local tools and inputs. SOURCE_COMMIT and MANIFEST.sha256 are inside each. Never replace dist from the previous alpha. Check permissions and all archive contents before public distribution. No publication or signing is performed.

## 中文操作要点

先从可信渠道核对两个归档和包内清单，分别解压到以版本命名的自有目录。工具只切换 active 文本标记。现有程序和编辑器不会自动跟随它。运行前保存旧版本、原始源码和已验证的测试产物。命令中的摘要指目标 CLI 本身。探针会实际执行，请只用自行检查过的文件。切换后探针失败会恢复原标记。断电或进程被强制终止时应检查标记，必要时直接使用保留的旧版。证书的结论仍只适用于指定有限源码函数。
