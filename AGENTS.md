# Agent大师开发指南

## 从哪里开始

- 先读需求和 `git status --short`，明确用户会看到哪些变化，以及怎样验证。
- [main.go](main.go) 创建 MyGo 原生窗口，`welcome.view` 绘制欢迎页。[mygo.json](mygo.json) 管理应用名、包标识和版本。
- [main_test.go](main_test.go) 用 MyGo 的无窗口测试器驱动同一个视图，验证用户操作，并输出浅色和深色预览。
- `references/` 是本地学习资料。应用、测试和打包都应能在全新克隆中独立运行。

## 在 macOS 上运行

使用 Git、Make 和 [go.mod](go.mod) 指定的 Go 工具链。MyGo CLI 由 Go 模块提供。

| 命令 | 结果 |
| --- | --- |
| `make dev` | 启动开发版，修改 Go 源码后自动重建窗口。 |
| `make check` | 校验依赖和格式，运行 `go vet` 与测试，预览图写入 `build/_artifacts/`。 |
| `make build` | 在 `build/` 的平台子目录里生成应用和磁盘映像。 |

## 改动与验证

1. 从用户操作追到实际执行的代码。修复问题时，先用旧行为复现，再用同一用例验证修复。涉及本机文件时，在测试临时目录中构造样例。
2. 运行 `make check`。界面改动要看两种外观的输出图，在 `make dev` 中确认窗口和交互。浏览器操作与验证优先使用 Codex 内置浏览器。
3. 涉及启动、资源或打包时，运行 `make build` 并打开生成的应用。检查本次提交的差异，在提交或 PR 中写清用户可见的变化、实际运行的检查和仍待验证的部分。
4. [macOS 工作流](.github/workflows/check.yml) 在主分支推送和 PR 上复查并保存 `macos-ui` 预览。复查时核对运行对应的提交。重复出现的问题优先补为回归测试，通用经验归入本指南。
