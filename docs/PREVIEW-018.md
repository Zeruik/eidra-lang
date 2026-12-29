# Eidra 0.18.0-alpha.1 · Checking calls / 调用检查

TechABJ · zeruik@qq.com · [Personal local evaluation](../LICENSE). No commercial use or redistribution. This unsigned preview adds no file access to the language. Use synthetic examples in a separate writable directory. Keep 0.17 installed separately for [rollback](UPGRADE.md).

Use [admit](ADMIT.md) when input may be outside a provider's integer ranges. It evaluates arguments once in source order and reports the first invalid declaration slot. Ordinary calls still trap. Internal failures and explicit preconditions remain strict. Use optional [ordered labels](LABELS.md) to check parameter spelling and order across modules.

仅供个人本地评估。两个整数即使范围相同，含义也可能不同。图书逾期首日免费，之后每本每天收费十个单位。把整组参数调换会触发 E1332。只交换等号右侧的值仍能编译，费用由 80 变成 50，项目断言 fiveDays 能发现。原有位置调用不变。参数越界可用 admit 处理，其他契约失败仍会终止执行。

Run from the extracted root with the selected bin on PATH. In PowerShell use the corresponding bin executable.

```sh
cd examples/loans
eidra run desk.eidra --project library.eidrap --engine ref
eidra build library.eidrap
eidra run desk.eidra --project library.eidrap --engine vm
eidra test library.eidrap
```

Expect 80, 50, domain_1, 0, domain_2. In the bundled VS Code extension open circulation.eidra and fines.eidra together. Follow days to its declaration. Swap the two labelled pairs and then undo. The editor only links open units.

For offline acceptance from the installed root, create an empty .local directory. Run python3 -I -B with qa/installed.py bin, qa/admission.py bin OLD_BIN, qa/bindery.py bin, qa/labels.py bin and qa/migration.py OLD_BIN bin. Replace OLD_BIN with the trusted 0.17 bin directory. Run qa/admit.test.js and qa/labelhost.test.js as isolated VS Code extension tests.

The finite receipt for fines.amount covers 49 pairs against its explicit postcondition. The adapter circulation.quote is proof_unknown. The interpreter and VM share the frontend. Tests do not prove a program, compiler or executable correct. 旧 0.17 工具无法执行采用新语法的程序，回退时须保留旧源码与旧字节码。有限回执不保证业务参数选择正确。
