# LugoTUI

[English](https://github.com/VintlGvard/LugoTUI/blob/main/README.md) · **Русский** · [简体中文](https://github.com/VintlGvard/LugoTUI/blob/main/README.zh-CN.md)

**Терминальные интерфейсы на Go и Lua.**

Пишите приложение целиком на Go или Lua. Можно и совместить: Go управляет состоянием и виджетами, а Lua задаёт их расположение.

[Попробовать Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [Быстрый старт](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [Примеры](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit: код на Lua и Сатурн в терминале](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

Нажмите **Run in browser** и введите `Aλ`. Выберите **Signal**, затем **Break slot**. Не кликая по полю, допишите `x`. LugoTUI отклонит правку интерфейса, а в поле останется `Aλx`.

## Запуск каталога виджетов

В терминале с установленным Go 1.24 или новее выполните:

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

**Tab** переключает фокус, **Ctrl+C** завершает работу. [Скачать CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

[Счётчик на Go](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [Приложение на Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [Go и Lua вместе](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## Пример приложения

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) показывает поступающий по частям отчёт рядом с изменениями кода. Нажмите **F4**, чтобы запустить воспроизведение, и **F2**, чтобы открыть палитру команд.

[Тестирование](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [Руководство для агентов](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [Бенчмарки](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [Участие в разработке](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
