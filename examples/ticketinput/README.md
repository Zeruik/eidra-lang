# 核对两份票务输入 · Reconcile two ticket inputs

在本目录使用 Eidra 0.22.0-alpha.1。所有输入均为源码里的虚构文本。
在干净的临时副本中执行下列命令，输出文件保留在当前目录。

Use Eidra 0.22.0-alpha.1 in a fresh copy of this directory. The sample uses
only synthetic strings in the source. Output files stay in this directory.

```sh
eidra test settle.eidrap
eidra run settle.eidra --project settle.eidrap --engine ref --json
eidra run settle.eidra --project settle.eidrap --engine vm --json
eidra link settle.eidra --project settle.eidrap --out linked.eidra
eidra verify linked.eidra --function agreement.due --out due.receipt.json
eidra-audit linked.eidra agreement.due due.receipt.json
```

两种执行器的 `data.value` 应相同。Both engines should report the same `data.value`.

```json
["23","both_mismatch","13","missing_marks"]
```

## 中文

从 [quote](settle.eidra) 开始读。先按 [字段名](named.eidra) 读取订单，再核对逐件凭条。
座位 S 每个 7，行李 B 每件 2。第一笔是 3 座和 1 件行李，先写行李也应收 23。
第二笔改为 1 座和 3 件行李，却沿用原凭条。总件数仍是 4，两类数量都错，必须拒绝。
第三笔凭条也改了，金额变为 13。最后一笔缺少凭条。

* 在临时副本里把第一笔的 bags 改为 extra，并同时清空凭条。应先得到
  `unknown_r1`。两行都写 seats 会得到 `duplicate_r2`，只写 seats 则为 `missing_k2`。
  r 指逻辑行，k 指字段声明顺序。
* [ticket](ticket.eidra) 区分 Seats 与 Bags，并保留输入位置。
  [slip](slip.eidra) 在运行时复核逐件标记。若两份输入同时被错分而且互相吻合，
  或者等量交换未改变计数，核对仍可能通过。
* 回执仅覆盖 [agreement.due](agreement.eidra) 的四个有界整数参数和所写后置条件。
  两份输入各有 9 种座位数和 7 种行李数，共 3,969 组。
  文本解析和整个 quote 仍为 `proof_unknown`。在原始副本只改 named.eidra
  中的 unknown_r 为 unlisted_r，另链为 altered.eidra，用旧回执核验应得到 E4101。
  它说明链接源码摘要变化，无法指出行为变化的根因。

## English

Start at [quote](settle.eidra). It reads an order by [field name](named.eidra)
before checking the item marks. A seat S costs 7 and a bag B costs 2.
Three seats and one bag cost 23 even when bags come first. Changing the
order to one seat and three bags while keeping the old marks still gives
four items. Both counts disagree, so the second quote fails. Correcting
the marks gives 13. The final quote has no marks.

* In a scratch copy, change bags in the first order to extra and clear its marks.
  Expect `unknown_r1` first. Repeating seats gives `duplicate_r2`.
  Supplying only seats gives `missing_k2`. Here r indexes logical rows
  and k indexes declared keys.
* [ticket](ticket.eidra) distinguishes Seats from Bags and retains source spans.
  [slip](slip.eidra) checks marks at runtime. Consistent misclassification
  of both inputs or a swap preserving equal counts can still pass.
* The receipt covers the stated postcondition of [agreement.due](agreement.eidra)
  for four bounded integers, with 9 seat counts and 7 bag counts per side
  (3,969 combinations). Parsing and the complete quote remain `proof_unknown`.
  Starting from clean inputs, replace only unknown_r with unlisted_r in
  named.eidra. Link to altered.eidra and audit that file with the old receipt.
  E4101 reports a changed source digest. It does not diagnose the cause of
  a behavioral change.

TechABJ · [个人本地评估许可 / Personal evaluation license](../../LICENSE)
