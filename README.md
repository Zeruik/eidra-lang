<img src="assets/mark.svg" width="84" alt="Eidra">

# Eidra Language · 0.1.1-alpha.1

**Define what must hold. Build what can be checked.**

Eidra is a small, offline programming language with checked arithmetic, named contracts, a reference interpreter and a portable bytecode VM. The finite checker can show where a contract fails and emit a receipt for independent replay. No API key or model is needed.

Eidra 是面向人和编程助手的离线语言实验。源码可以直接解释，也可以编译成可移植字节码。失败时可以定位到具体契约，把反例生成回归用例，再用独立程序复核新证书。

[Upgrade and rollback · 升级与回退](docs/UPGRADE.md) · Inspect old images without executing them with `eidra inspect sample.eib --json`.

## Start locally · 本地开始

Build with the [locked Go toolchain](toolchains.lock.json) using `go build -trimpath -buildvcs=false -o ./bin/ ./cmd/...`. Run from the repository root. Windows PowerShell accepts the same relative commands. Use fresh output names on repeat runs.

使用锁定版本的 Go 从根目录构建。已有原生工具的用户可以直接运行。输出文件默认拒绝覆盖。

```sh
./bin/eidra run examples/hello.eidra
./bin/eidra check examples/signal.eidra --json
./bin/eidra compile examples/signal.eidra --out sample.eib
./bin/eidra run sample.eib
./bin/eidra test sample.eib
./bin/eidra verify examples/signal.eidra --out sample.receipt.json
./bin/eidra-audit examples/signal.eidra normalize sample.receipt.json
```

The synthetic signal example returns **21** for five readings. Its function `normalize` has 17 possible inputs, of which 16 meet the precondition. 复核结果只适用于具名函数、原始源码和声明的有限域。编译器、机器码和需求本身均未获得形式证明。**EIB contains the full source, including comments.**

## Try a disagreement · 比较两份通过核验的实现

```sh
./bin/eidra compare examples/review/baseline.eidra examples/review/mutant.eidra --function normalize
```

Both satisfy an incomplete contract. At 9 one returns 8 and the other 7. Exit 4 requests review. 主示例补充了区间外的精确结果约束，可以拒绝错误实现。

## Architecture · 架构

```mermaid
flowchart LR
 S[UTF-8 source] --> F[Lexer · Parser · Types]
 F --> R[Reference interpreter]
 F --> I[EIR 1] --> B[EIB 1] --> V[VM]
 R --> P[Finite table]
 P --> K[Replay kernel]
 S --> K
 K --> A[Accept or reject]
 F --> D[JSON · LSP · MCP]
 style F fill:#141020,stroke:#A889FF,color:#F2EFFF
 style K fill:#141020,stroke:#5CC8FF,color:#F2EFFF
```

[Language](docs/SPEC.md) · [Verification](docs/VERIFICATION.md) · [Bytecode](docs/BYTECODE.md) · [Agent skill](.agents/skills/eidra-contracts/SKILL.md) · [Progress](docs/STATUS.md) · [Roadmap](docs/MASTER-PLAN.md)

Set the VS Code user setting `eidra.executable` to an absolute trusted binary path. The extension in editors/vscode uses full-document LSP sync. Other hosts can run `eidra mcp` over stdio. 仅在已授权的项目中启用，MCP 只接收内联文本。

© 2026 **TechABJ** · zeruik@qq.com · [Evaluation license](LICENSE) · [Third-party notices](NOTICE)

[Portable installation · 安装与回退](docs/RELEASE.md)

Historical 0.1.0-alpha capture · 首版历史截图

![Local report captured in Edge from actual Windows CLI output](assets/report.png)

## Version 0.1.1-alpha.1 · 验收范围

Windows and independent Linux x86_64 tests covered portable installation, upgrade and rollback. The public snapshot preserves the tested executables and replaces machine-specific packaging checks with portable checks. The original candidate ID is 3fc0dfdaf84b7f8f188347dc7401ed0597672e71. The public history starts separately.

Windows 与独立 Linux 已验证便携安装、升级与回滚。公开快照保留已测二进制，调整打包路径检查和发布文档。独立校验仅覆盖有限源码函数，前端仍共享。首版截图仅作历史演示。

Claude Code MCP initialization and tool discovery were observed. Protocol tests invoked the tools. Claude Code tool calls, TechCode integration and vulnerability scanning remain unverified. No model is required.

Claude Code 仅验证 MCP 初始化与工具发现。实际调用由协议客户端完成。Claude Code 工具调用、TechCode 集成与漏洞扫描尚未验证。
