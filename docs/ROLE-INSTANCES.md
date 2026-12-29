# Static role instances · edition 1 development

A call creates a logical substitution, never a second lowered body. Eager monomorphization would duplicate identical Int layouts. A direct-call list alone hides generic forwarding through private helpers. Instead compute the least set of (qualified declaration, canonical distinct integer identity) pairs per linked entry.

1. Type-check every argument first. Every checked call with a concrete role seeds one pair, even in tests, unused functions, contracts and dead branches. Abstract T passed from f to g creates an edge f → g. A concrete call inside an abstract function is still a seed.
2. For each (f,R) include (g,R) for each forwarding edge. Deduplicate cycles and repeated calls. Use declaration traversal and argument-check order, then FIFO propagation. Reject pair 257 with E1339 at the originating concrete call. List the target and role that exceeded the bound. This new development limit matches the 256 declaration ceiling and bounds report and propagation space independently of token count. A dev.2 program above the limit must split its entry or keep the older tool. No published 0.20 program has a binder.
3. Report pairs in qualified function and role order in project, build and successful replacement checks. A rejected entry has no candidate set. An entry with no instances may omit roleInstances. When its last pair disappears, afterRoleInstances is explicitly empty. An empty set still allows abstract declarations. This is a static overapproximation of use. Neither traces nor proof receipts are inferred.
4. Recompute from the exact allowed module graph. Compare the newly generated image AND sidecar before reporting unchanged. An old image remains a runnable snapshot. Explicit --changed names select work according to the current graph, so rebuild all entries after changing import topology. No persistent checked-code cache. Runtime budgets, permissions, effects and EIB 1 stay fixed. Generic contracts remain proof_unknown.

## 库存分配与复验 · dev.3

[七个文件模块](../examples/stock) 中，货架、预订、损耗都导出 Count。发货入口有六个逻辑实例，盘点入口有两个。每个入口只生成一份 current 和一份私有 choose。项目检查输出中的实例包含私有转发依赖，不授予调用权限。空列表字面量缺少类型见证会触发 E1110，示例先解包两次读数，再构造列表。参数依次求值，函数体内按顺序传播第一个业务错误。

From examples/stock with the development CLI available, use these commands in a disposable copy.

```sh
eidra project stock.eidrap
eidra build stock.eidrap --json
eidra test stock.eidrap --engine ref
eidra test stock.eidrap --engine vm
eidra run dispatch.eidra --project stock.eidrap --engine ref
```

For automated replay in a fresh checkout use separate trusted binary directories for dev.2 (8b68950), 0.20.0-alpha.1 and this checkout. The last command needs a local VS Code executable.

```sh
mkdir -p .local bin
go build -buildvcs=false -trimpath -o bin/ ./cmd/...
go test ./...
go vet ./...
python3 -I -B qa/stock.py bin "$DEV2_BIN"
python3 -I -B qa/migration.py "$OLD_020_BIN" bin
python3 -I -B qa/closinghost.py "$VSCODE" stockhost bin
```

### Observations

* Windows and Ubuntu under WSL2 independently built the CLI and auditor. The two entries produced the following matching image SHA-256 digests. The dev.2 binaries also produced identical images. The source checker records logical instances outside EIB in the build manifest.

| Entry | Result | Steps | Allocation charge | SHA-256 |
| --- | ---: | ---: | ---: | --- |
| dispatch | 9 | 196 | 5696 | a077c2d599fb0bbfbf03d87515fc671c7553130121d91cf39f57816ee767f397 |
| census | 16 | 70 | 2016 | f44e1b6c947f67c2617b9b24659986eaeb1285bc15633daaa75763be09ee89ce |

* Reference evaluation, VM and a three-way concrete expansion agreed. Each ran with exact fuel and rejected one step less with E2001. Counters measure abstract budgets. A 16-function forwarding cycle with 16 identities reached exactly 256 pairs, including duplicate seed calls. One more pair triggered E1339. The cycle was type-checked only.
* [VS Code on Windows](stock-host.json) navigated to the same declaration with three distinct inferred types. Swapping the second argument alone gave E1301 on damage.checked(reserved). Repair cleared it. Hiding current rejected both entries. Changing both producer and reader from booked to shelf passed checking, reduced the dispatch set to four and failed shipping#order. The earlier [raw text reversal](ROLE-PARAMETER.md) remains a separate negative control.
* Changing only choose to take the first reading left all pairs identical but invalidated both digests. The new outputs were 20 and 20. Both engine suites detected the change. Old images retained 9 and 16. After dropping the census import, selecting readings alone omitted census. Selecting the edited consumer produced 14 and matched a full build.
* The initial recovery experiment expected automatic overwrite. A mismatched sidecar or image actually returned E3002 and retained both files. Moving that pair aside in the synthetic workspace and rebuilding restored the expected bytes. A type error also left previous artifacts intact.
* Both portable migration runs rejected a wrong digest, rolled back a failed smoke check and switched between 0.20 and dev.3. The signal normalize eidra.receipt/1 digest remained b50b159b4358636d9b80ef2cdffe2121b13208f3fb8df6227635925052de7869. Only 16 of 17 scalar inputs were admissible there. Generic current, choose and balance.free all returned proof_unknown. Runtime test agreement establishes no compiler or whole-program proof.
* WSL2 used an unprivileged native Linux build with a pinned Go archive. The existing wsl.conf warning was left untouched. No Linux Code executable was available. Standalone Linux host, Linux IDE and final release archives remain unverified. No release.
