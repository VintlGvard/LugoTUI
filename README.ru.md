# LugoTUI

[English](https://github.com/VintlGvard/LugoTUI/blob/main/README.md) · **Русский** · [简体中文](https://github.com/VintlGvard/LugoTUI/blob/main/README.zh-CN.md)\
[![CI](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml/badge.svg)](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml) ![Coverage](https://img.shields.io/endpoint?url=https://vintlgvard.github.io/LugoTUI/coverage.json)

**Декларативные терминальные интерфейсы на Go и Lua.**

Пишите реактивные приложения на Go или Lua. В гибридном режиме Go управляет состоянием и виджетами, а Lua задаёт их расположение.\
Pure Go · CGO не требуется · Lua 5.1 · Linux / macOS / Windows

[Попробовать Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [Быстрый старт](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [Примеры](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit: код на Lua и Сатурн в терминале](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

Нажмите **Run in browser** и введите `Aλ`. Выберите **Signal**, затем **Break slot**. Не кликая по полю, допишите `x`. LugoTUI отклонит правку интерфейса, а в поле останется `Aλx`.

## Возможности

- Собирайте интерфейсы с помощью Flexbox и Grid.
- Меняйте раскладку на Lua без перезапуска. Если в правке ошибка, на экране останется последний рабочий вариант.
- Используйте редакторы, виртуальные списки, диалоги, Markdown, сравнение кода и собственные области отрисовки.
- Проверяйте ввод с клавиатуры через Pilot и изучайте дерево виджетов в DevTools.
- Подключайте локальные инструменты и ИИ-агентов через IPC в формате JSON Lines. По умолчанию он отключён.

## Быстрый старт

Для запуска каталога виджетов нужен Go 1.24 или новее:

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

**Tab** переключает фокус, **Ctrl+C** завершает работу. [Скачать CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

Чтобы добавить LugoTUI в существующий модуль Go, выполните:

```sh
go get github.com/VintlGvard/LugoTUI@v0.5.0
```

[Счётчик на Go](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [Приложение на Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [Go и Lua вместе](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## Минимальный пример на Lua

Сохраните код в `app.lua`:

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

Введите заметку. В файле замените `Draft` на `Review` и сохраните его. Подпись изменится, а заметка останется в поле.

## Пример приложения

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) показывает поступающий по частям отчёт рядом с изменениями кода. Нажмите **F4**, чтобы запустить воспроизведение, и **F2**, чтобы открыть палитру команд.

[Галерея виджетов](https://vintlgvard.github.io/LugoTUI/docs/widget-gallery.html) · [Сравнение фреймворков](https://vintlgvard.github.io/LugoTUI/docs/comparison.html) · [История изменений](https://vintlgvard.github.io/LugoTUI/changelog.html)

[Тестирование](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [Руководство для агентов](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [Бенчмарки](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [Участие в разработке](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
