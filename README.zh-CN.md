# LugoTUI

[English](https://github.com/VintlGvard/LugoTUI/blob/main/README.md) · [Русский](https://github.com/VintlGvard/LugoTUI/blob/main/README.ru.md) · **简体中文**\
[![CI](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml/badge.svg)](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml) ![Coverage](https://img.shields.io/endpoint?url=https://vintlgvard.github.io/LugoTUI/coverage.json)

**用 Go 和 Lua 构建声明式终端界面。**

你可以用 Go 或 Lua 编写响应式终端应用。在混合模式下，Go 管理状态和控件，Lua 负责布局。\
Pure Go · 无需 CGO · Lua 5.1 · Linux / macOS / Windows

[体验 Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [快速入门](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [示例](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit：左侧是 Lua 布局代码，右侧是终端中绘制的土星](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

点击 **Run in browser**，输入 `Aλ`。依次点击 **Signal** 和 **Break slot**，无需再次点击输入框，直接输入 `x`。虽然布局更新被拒绝，输入框中仍会显示 `Aλx`。

## 主要功能

- 使用 Flexbox 和 Grid 编排响应式界面。
- 无需重启即可热重载 Lua 布局。更新失败时，界面会保留上一次可用的布局。
- 组合使用编辑器、虚拟列表、对话框、Markdown、差异视图和自定义画布。
- 用 Pilot 测试键盘交互，在 DevTools 中查看控件树。
- 按需启用 JSON Lines 格式的本地 IPC，让开发工具和 AI 智能体查看界面状态。

## 快速入门

使用 Go 1.24 或更高版本运行控件示例集：

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

按 **Tab** 切换焦点，按 **Ctrl+C** 退出。 [下载 CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

也可以将 LugoTUI 添加到现有的 Go 模块中：

```sh
go get github.com/VintlGvard/LugoTUI@v0.5.0
```

[用 Go 编写计数器](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [运行 Lua 应用](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [混合使用 Go 和 Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## 最小 Lua 示例

将以下代码保存为 `app.lua`：

```lua
local ui = require("ui")
return {
  api_version = 1,
  view = ui.column {
    ui.text { text = "Draft" },
    ui.input { id = "note", bind = "note", placeholder = "Type here" },
  },
}
```

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0 --app app.lua
```

在输入框中写一条笔记。将文件中的 `Draft` 改为 `Review` 并保存。标签会更新，笔记仍保留在输入框中。

## 完整应用示例

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) 在代码差异旁逐段显示报告。按 **F4** 开始回放，按 **F2** 打开命令面板。

[控件图集](https://vintlgvard.github.io/LugoTUI/docs/widget-gallery.html) · [框架对比](https://vintlgvard.github.io/LugoTUI/docs/comparison.html) · [更新日志](https://vintlgvard.github.io/LugoTUI/changelog.html)

[测试](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [智能体指南](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [性能测试](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [参与贡献](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
