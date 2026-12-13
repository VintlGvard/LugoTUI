# LugoTUI

[English](https://github.com/VintlGvard/LugoTUI/blob/main/README.md) · [Русский](https://github.com/VintlGvard/LugoTUI/blob/main/README.ru.md) · **简体中文**

**用 Go 和 Lua 构建终端界面。**

你可以只用 Go 或 Lua 编写应用，也可以让 Go 管理状态和控件，用 Lua 定义布局。

[体验 Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [快速入门](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [示例](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit：左侧是 Lua 布局代码，右侧是终端中绘制的土星](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

点击 **Run in browser**，输入 `Aλ`。依次点击 **Signal** 和 **Break slot**，无需再次点击输入框，直接输入 `x`。虽然布局更新被拒绝，输入框中仍会显示 `Aλx`。

## 运行控件示例集

安装 Go 1.24 或更高版本后，在终端运行：

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

按 **Tab** 切换焦点，按 **Ctrl+C** 退出。 [下载 CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

[用 Go 编写计数器](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [运行 Lua 应用](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [混合使用 Go 和 Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## 完整应用示例

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) 在代码差异旁逐段显示报告。按 **F4** 开始回放，按 **F2** 打开命令面板。

[测试](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [智能体指南](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [性能测试](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [参与贡献](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
