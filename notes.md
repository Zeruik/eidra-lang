# Eidra 0.22.0-alpha.1 · Personal evaluation / 个人评估预览

When a locked delivery has two boxes and three cards, replacing the box count with 501 should leave a difference of one. An incorrect guard stops at policy line 10. Weakening the postcondition can turn that exception into cartons_high even though both project test runs and the finite check pass. Use the [review walkthrough](https://github.com/Zeruik/eidra-lang/blob/v0.22.0-alpha.1/docs/REVIEW-CASES.md) to see the two mismatches on each engine at desk line 3. That line observes the result. It does not identify the root cause.

Download the Windows x64 ZIP or Linux x64 tar.gz and verify SHA256SUMS against a trusted copy before unpacking to a new user-owned directory. Check MANIFEST.sha256 and SOURCE_COMMIT. Run bin/eidra version (bin/eidra.exe on Windows). No global installation required. Keep 0.21 in its own directory for [rollback](https://github.com/Zeruik/eidra-lang/blob/v0.22.0-alpha.1/docs/UPGRADE.md). Run only trusted sources. In the extracted root create .local and .local/reports, then run the following with Python 3.12 or use python3 on Linux.

```sh
python3 -I -B qa/evidence.py bin .local/reports
```

Open examples/receiving/desk.eidra and then .local/reports/weakened.json with the bundled VS Code extension. Choose **Eidra: Show Review from Active JSON**. Review reads fixed examples from stdin. The displayed report is historical and unsigned. Replay with --expect to compare a trusted digest.

[Generic postconditions](https://github.com/Zeruik/eidra-lang/blob/v0.22.0-alpha.1/docs/ROLE-LAWS.md) compare ordered values at runtime. The [selector rule](https://github.com/Zeruik/eidra-lang/blob/v0.22.0-alpha.1/docs/FINITE-SELECTOR.md) checks a restricted source fragment with a shared typed frontend. Eight of 32 representatives are excluded by ready in this example. The six business examples are separate. The whole intake.balance remains proof_unknown. Equal differences can hide wrong choices. No compiler, binary or full application proof, production assurance or vulnerability clearance.

## 中文操作与边界

选择 Windows x64 ZIP 或 Linux x64 tar.gz，核对可信 SHA256SUMS，解压到独立目录并检查 MANIFEST.sha256 和 SOURCE_COMMIT。保留旧版目录以便回退。只运行可信示例。Windows 在解压目录新建 .local 和其子目录 reports，执行 `py -3.12 -I -B qa/evidence.py bin .local/reports`。Linux 使用上方命令。启用随包的 VS Code 扩展，先打开 examples/receiving/desk.eidra，再打开报告 JSON，执行上方审查命令。

依次查看 normal、wrong、weakened、private。冻结入库时有两箱三张卡，超限修订应被忽略，差值应为 1。错误实现违反 keep。同步削弱契约后，项目测试和有限检查都能通过，独立预期仍能发现错误。私有辅助函数变化也会使旧回执失效。运行时泛型后置条件、有限代表输入和六条业务预期分别回答不同问题。相同差值可能掩盖错误，完整流程仍未证明。报告不带签名，不保证调用路径、业务规则、编译器或二进制正确。

TechABJ · zeruik@qq.com · [License / 许可](https://github.com/Zeruik/eidra-lang/blob/v0.22.0-alpha.1/LICENSE). Personal local evaluation and contributions to the original repository only. No commercial use or redistribution. 仅限个人本地评估及向原仓库贡献，不许可商用或再分发。
