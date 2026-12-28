# Research ledger · 设计研究与来源

2026-12-27 · 本表记录设计调研。参考资料均未作为源码或依赖引入。仓库许可证是初筛，具体目录、文档、工具及其依赖可能另有条款。二进制随附的第三方材料以 NOTICE、锁文件和 SBOM 为准。

## 从可检查性出发

[Rattle 语言说明](https://github.com/anthropics/rattle/blob/main/rattle/README.md) 与 [项目许可](https://github.com/anthropics/rattle) 介绍了契约、借用和针对中间表示的证明，后端结论有外部代码等适用条件。前端翻译正确性、资源耗尽和自举链各有可信假设，现阶段平台也有限制。主仓采用 Apache-2.0，另有分目录例外。Eidra 自行定义语法、IR 和有限规则，不复用实现，不继承这些结论。参考 [Anthropic 的形式验证研究](https://www.anthropic.com/research/formal-verification)，把可重放的机器判断和用户意图区分开。

| 方向及原始资料 | 可借鉴的机制和代价 | 本项目决定及许可初筛 |
|---|---|---|
| [Dafny](https://dafny.org/dafny/DafnyRef/DafnyRef) | 前后条件和循环不变量简洁，自动推理的失败原因可能难解释 | 保留具名义务和具体反例。[主项目 MIT](https://github.com/dafny-lang/dafny/blob/master/LICENSE.txt) |
| [Why3](https://www.why3.org/) | 分离条件生成与多个后端，需管理外部求解器和版本 | 先独立重检，未来引入适配层。[软件包 LGPL-2.1-only](https://opam.ocaml.org/packages/why3/) |
| [Lean](https://lean-lang.org/doc/reference/latest/) | 策略与证明核分工，完整依赖类型系统成本高 | 只为有限片段维护独立核。[Apache-2.0](https://github.com/leanprover/lean4) |
| [F*](https://fstar-lang.org/) | 精化类型与效应增强表达能力，也增加类型和证明负担 | 从显式参数区间开始。[Apache-2.0](https://github.com/FStarLang/FStar) |
| [SPARK](https://github.com/AdaCore/spark2014) | 对受限子集做数据流和安全检查，工具链专业性较强 | 将诊断和静态保证按阶段分开。仓库 GPL-3.0，未集成运行库或工具 |
| [Verus](https://verus-lang.github.io/verus/guide/) | 在系统编程环境验证规范，依赖 SMT 语义与可信接口 | 记录无证明和错误的区别。[MIT](https://github.com/verus-lang/verus/blob/main/LICENSE) |
| [Koka](https://koka-lang.github.io/koka/doc/book.html) | 效应多态更灵活，推断和实现复杂 | 首版纯函数和输出任务二分。[Apache-2.0](https://github.com/koka-lang/koka/blob/dev/LICENSE) |
| [Rust](https://doc.rust-lang.org/book/ch04-01-what-is-ownership.html) | 所有权静态约束别名，资源生命周期规则有学习成本 | 先用不可变值，后续验证线性资源提案。[MIT 或 Apache-2.0](https://github.com/rust-lang/rust/blob/main/COPYRIGHT) |
| [Zig](https://ziglang.org/documentation/master/) | 显式分配器利于审查成本，手工资源管理增加负担 | 运行时显式记录逻辑分配预算。[MIT](https://github.com/ziglang/zig) |
| [TypeScript](https://www.typescriptlang.org/docs/handbook/type-compatibility.html) | 工具友好，部分兼容性有意接受不健全情况 | 提供语言服务和结构化反馈，核心无隐式类型转换。[Apache-2.0](https://github.com/microsoft/TypeScript) |
| [WebAssembly](https://webassembly.github.io/spec/core/) | 便于可移植执行，仍需宿主和受控导入 | 后续后端候选，先固定陷阱语义。[规范与实现分许可](https://github.com/WebAssembly/spec/blob/main/LICENSE) |
| [LLVM](https://llvm.org/docs/LangRef.html) | 优化与平台支持广，需谨慎处理溢出、未定义值和依赖体积 | 留待翻译验证实验。[Apache-2.0 with LLVM exceptions](https://github.com/llvm/llvm-project/blob/main/llvm/LICENSE.TXT) |
| [Cranelift](https://cranelift.dev/) | 快速原生生成与翻译验证值得研究，嵌入和新可信边界有成本 | 作为候选对比。[Wasmtime 根许可](https://github.com/bytecodealliance/wasmtime/blob/main/LICENSE) 以 Apache-2.0 为基础，具体 crate 另核 |

## 研究如何改变实现

- [Verus-SpecGym](https://arxiv.org/abs/2605.26457) 和 [When Correctness Feedback Erases Evidence](https://arxiv.org/abs/2610.20676) 关注规范与意图之间的缺口。先单独构造能满足旧条款却违反期望的例子，再补条款。已落实为 examples/review、guard、compare 和 TestUnderspecification。
- [Automated Testing and Repair for Verified Compilers](https://arxiv.org/abs/2607.28928) 和 [Axon 编译器研究](https://arxiv.org/abs/2605.01660) 提示分别检查编译、测试、证明和规范。Eidra 已用参考求值与 VM 逐步差分、证书变异与独立重放。后续尝试可检查优化及指令级翻译验证，未将论文中的结论套用到当前实现。
- 所有论文只作方法参考。新的迭代需记录对照输入、可证伪预期、失败与适用范围，再决定是否采纳。

## 名称与工具链

GitHub 精确目标查询与仓库名称搜索，npm、PyPI、crates.io 的 eidra 与 eidra-lang，及 Open VSX 搜索未见对应条目。时间以本页日期为准。已有 [Eidra 咨询品牌](https://www.eidra.com/about)，本语言标注作者、独立归属与限定仓库名。此记录不保证长期可用性，也不代表商标许可。构建工具按 [Go 官方目录](https://go.dev/dl/) 逐端锁定，许可见 [Go license](https://go.dev/LICENSE)。
