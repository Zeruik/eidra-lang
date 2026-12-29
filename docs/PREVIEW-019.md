# Eidra 0.19.0-alpha.1 · Stock and invoices / 补货与账单

TechABJ · zeruik@qq.com · [Personal local evaluation](../LICENSE). No commercial use or redistribution. This unsigned preview adds no file permissions. Keep 0.18 in its own directory for [rollback](UPGRADE.md).

库存 12 件、预留 5 件、目标可用量 10 件，需要补 3 件。每件 40 分，抵扣 20 分后应付 100 分。五个文件把库存计算与账单校验连起来。请先核对 SHA256SUMS，在独立目录解压，以下命令从 examples/supply 运行。Windows 请将 ../../bin/eidra 替换为 ..\..\bin\eidra.exe。

From examples/supply in a fresh writable extraction, run the reference interpreter, build a portable image, execute it and check the business assertions.

```sh
../../bin/eidra run supply.eidra --project supply.eidrap --engine ref
../../bin/eidra compile supply.eidra --project supply.eidrap --out supply.eib
../../bin/eidra run supply.eib
../../bin/eidra test supply.eidrap
```

Expect 100, excess_credit, price_limit, 0. The third row needs 13 units at 40 cents. The price exceeds the limit before the invalid coupon is read.

In the bundled VS Code extension open the five .eidra files together. Follow ledger.replenish and billing.invoice from supply.eidra. Replace stock = counted with stock = amounts.voucher(1). E1301 identifies the credit where stock was expected. Run `../../bin/eidra build supply.eidrap` to check the edited project. A failed build leaves the last good image intact. Undo and rebuild before relying on its output.

独立整数类型从构造完成后区分用途。把 shelf(stock) 和 hold(held) 的原始输入调换仍能编译，项目测试会在 payment 失败。此处保留这个反例。模块可见性不提供安全隔离。

Only the owner converts [distinct integer roles](ROLES.md). A [checked result](ROLE-RESULTS.md) keeps the success type through try and preserves the first failure. The separate invoice example has a finite check for packs on 501 inputs. The combined purchase function returns proof_unknown. No whole-program, compiler or binary proof is claimed.

For an offline replay create .local under the extracted root and run python3 -I -B qa/supply.py bin OLD_BIN with the trusted 0.18 bin path. The test edits temporary copies only. Use qa/role_receipts.py with the same arguments for cross-version evidence.
