# LugoTUI v0.4.1 — аудит кандидата

**Вердикт: `NOT_READY`.** Кандидат сохраняет проверенную форму опубликованного Go API. Исторический архив найден и сверяется; Linux и Windows прошли нативные проверки на `11842e6`. Проверка восстановления termios на macOS и заключительный soak продолжаются. Это не объявление релиза.

## PATCH-000 — вход

- План: внешний `~/Рабочий стол/task.md`, `PATCH-000`–`PATCH-016`. Существующие рабочие правки не сбрасывались. HEAD и тег v0.4.0: `4206002e21a283d52f2e96cb7475b00bc58c9762`; v0.3.3: `fe9a1266daf6dd34f34bd05acdaed79f7bd402fb`. Входящий Sol diff был в unstaged рабочем дереве (34 tracked paths и 7 untracked), staged diff пуст. Сохранены входящий diff `91df3ddf34e2dc79a73b80be5b0d639f2ec6faf494ea3272a203e63ce0d1e613` и архив untracked `93cfcf96fb12bb93962034e80dc33167894b368b5b15d67862f215da55c3467d` (SHA-256).
- На первом локальном проходе `Audit-0.4.0.md` и прежний `task.md` отсутствовали в checkout. Позже найдены оригиналы, сверены отдельно, см. исторические карточки ниже. Оригиналы, внешний план и `Idea.md` не перезаписывались.
- Linux amd64; Go `1.27.4-X:nodwarf5` и минимальный Go `1.24.0`. `go.mod`/`go.sum` не менялись: tcell 2.13.10, uniseg 0.4.7, gopher-lua 1.1.2. Production build с `CGO_ENABLED=0`, race с поддерживаемым CGO. Task и `golangci-lint` отсутствуют, `NOT_RUN`; Makefile, Taskfile и workflow CI прочитаны.

## S01 — повторная проверка Sol

| Карточка | Статус | Доказательства и границы |
| --- | --- | --- |
| PATCH-001 / A01, A12 | `VERIFIED_EXISTING` для A01; A12 — замеры ниже | `TestFailedLuaActionRestoresDispatchTable` и `TestFailedLuaActionRestoresFunctionEnvironment` падают на архиве v0.4.0 и проходят в кандидате. Снимок сохраняет исходные Lua tables, function Env и upvalues; это откат достижимого состояния, не всей VM. |
| PATCH-002 / A02, A03, A06 | `VERIFIED_EXISTING` | На архиве v0.4.0: запись clipboard во время failed action/reload, пропуск nested sequence leaves, alias staged sequence. Кандидат проходит эти тесты и `TestFailedGoActionRestoresRuntimeSettings`. Добавлена отдельная проверка ошибочного clipboard backend, read-your-writes, last-write-wins и запрета init writes. Post-commit ошибки не отменяют уже запущенные эффекты или committed model. Полный oracle capacity/cancellation для nested effects не построен. |
| PATCH-003 / A04, A05 | `VERIFIED_EXISTING` на проверенных путях | На теге startup panic выходит из managed runner, а reload теряет тему; те же тесты проходят в кандидате. `TestReloadCancelsTask` и тесты managed runner прошли на Linux. Не вся native lifecycle matrix выполнена. |
| PATCH-004 / A07, A08, A13, A15 | `VERIFIED_EXISTING` | Архив v0.4.0 подтвердил неверный origin, смену focus при rejected apply и потерю staged patch/events при reentry. Кандидат проходит эти проверки, oracle retained/reactive и scoped identity. Patch-only не запускает общее назначение ID. |
| PATCH-005 / A09, R02 | `FIXED_VERIFIED` | `TestPublishedNodeCache`: архив v0.4.0 — PASS; входящий diff — compile failure (`Node.Cache undefined`, keyed field отсутствует); кандидат — PASS. Тип `core.Instance`, порядок полей `Node`, методы и единственный путь кеша восстановлены; `CloneNode` снова сбрасывает line cache. Плоские селекторы v0.3.3 остаются историческим breaking change v0.4.0, а не новым breaking change патча. |
| PATCH-006 / A10, A11, A14 | `VERIFIED_EXISTING` на проверенных путях | Binary search сравнивается с линейным reference на повторяющихся строках, пустом тексте, Unicode, разных ширинах и scroll. Visual context не конструирует mutating callbacks. Рабочий Text/Button MVP и drift test проходят; полного widget SDK не заявляем. |

## S02 — совместимость и открытые риски

| Карточка | Статус | Решение |
| --- | --- | --- |
| PATCH-007 / R02 | `VERIFIED_EXISTING` для извлечённой формы API | Снимки `go/types` из `go list -export -deps -json` для root и `tui/`: 974 записи на v0.3.3, 1014 на v0.4.0 и 1014 на кандидате. У тега и кандидата записи побайтно одинаковы в JSON (экспорты, типы, прямые доступные поля и позиции, алиасы, методы из method sets и значения констант). Это ограниченный source ledger, не доказательство бинарного ABI или поведения. Сохранён опубликованный `Node.Cache`; `Theme` и `Options` рекомендуется инициализировать именованными полями; для v0.3.3 см. [миграцию](docs/architecture.md). |
| PATCH-008 / R01 | `VERIFIED_EXISTING` для MVP; полный контракт `DEFERRED` | Каталог воспроизводится `go test ./internal/core -run '^TestComponentSchemaReference$' -update-schema-reference`; обычный `go test ./...` проверяет drift. Есть отрицательные Go/Lua/IPC fixtures для text/button/input/list/row; полного oracle по common props/defaults всех kinds нет. Каталог не является allowlist. |
| PATCH-009 / R03 | `BY_DESIGN` для cooperative cancellation; дополнительный oracle `NOT_RUN` | Guard проверяет pending/running при admission, а таймер запускает ранее принятую задачу позже. 32 — предел pending на runtime, а не обещание жёсткого предела физически исполняющихся callbacks всех поколений. Разночтение в таблице ошибок IPC исправлено. Current scheduler tests проходят; отдельный barrier replay delayed admission не выполнен. |
| PATCH-010 / R04 | `BY_DESIGN` для inter-read; native gate `BLOCKED` | Существующий контракт не обещает максимальный возраст всего кадра: размер и число соединений ограничены отдельно. Unix worker/socket и IPC suites запущены; Windows ACL и живой named pipe — отдельный обязательный gate. |
| PATCH-011 / R06, R07 | `DEFERRED` для полного oracle; проверенные контракты `VERIFIED_EXISTING` | `ApplyJSON`/`AgentReply` отвергают reentry в action. Никакой новый запрет не добавлен для доверенных Go callbacks; `StartTask` немедленный, `Close` принадлежит владельцу. Не заявляется транзакционность внешнего I/O или всех публичных lifecycle-вызовов. Canvas `SetCell` — запись одной ячейки; `Print` использует grapheme widths. Native/fault матрица Canvas и terminal не завершена. |

## S03 — обязательные gates

- **PATCH-012 / R05** — `BLOCKED`: 5% зафиксировано как порог расследования, не как автоматический критерий; reference cached textarea должен давать 0 allocs/op. Для полной приёмки нужны ещё длительная нагрузка с контролируемым потоком, IPC/reload/resize latency и независимые native measurements.
- **PATCH-013** — Linux unit/race/vet и minimum-Go build/test/vet прошли. Интерактивный sandbox — **`FIXED_VERIFIED`**: на теге и во входящем коде реальный PTY получал `open /dev/tty: no such device or address`, поскольку `bwrap --new-session` оставляет процесс без controlling tty. Для sandbox-child используется `tcell.NewStdIoTty` и `NewTerminfoScreenFromTty`; `--new-session`, namespaces, mounts, limits и запрет socket не изменены. [`pty_smoke.py`](.github/scripts/pty_smoke.py) теперь подтверждает первый кадр, Ctrl+Q и точное восстановление termios. Обычный PTY также прошёл resize, failed reload с диагностикой и успешный reload. Sandbox resize, PTY paste и forced-crash cleanup не выполнены. На macOS и Windows native **NOT_RUN**, следовательно gate **BLOCKED**. Кросс-сборка не подтверждает ACL, восстановление консоли или clipboard fallback.
- **PATCH-014** — историческая сверка завершена после нахождения архива, см. таблицу ниже. Тест `TestOSC52ClipboardAndThemeStyle` проверяет, что ошибка записи не затирает clipboard cache. Для неизменного Goluam `7356f4c` на архивах v0.3.3, v0.4.0 и рабочем дереве воспроизвёлся один и тот же `TestAppBracketedPasteSubmitDetachAndCancel`: `paste called Lua: before=1 after=2`. `App.paintCanvas` включает `inputHeight` в `layoutCacheKey`; paste двух строк меняет высоту с 3 до 4, и рендер приложения вызывает `bridge.RenderFrame` на cache miss. Проверка неизменности числа Lua-вызовов противоречит этому поведению. В LugoTUI `OnPaste` отрабатывает, а тест проверяет полученный текст до падающего assertion. Владелец follow-up — Goluam; исходники не менялись.

### Замеры кандидата

Linux amd64, governor `powersave`, начальный load average `2.73/1.85/1.35`, Go `1.27.4-X:nodwarf5`, `GOMAXPROCS=2`, `-test.cpu=2`, `-test.benchtime=100ms`, десять запусков на ревизию с ротацией порядка. Использованы одинаковый benchmark source и публичные методы. Таблица — медианы по запускам; p95 не выводится из `ns/op`. Headless-замеры сняты до последней правки sandbox screen, которая не вызывается этими нагрузками.

| Нагрузка / метрика | v0.3.3 | v0.4.0 | Кандидат |
| --- | ---: | ---: | ---: |
| Cached textarea, мкс/op / allocs | 58.39 / 0 | 133.29 / 19 | 59.81 / 0 |
| Render diff, мкс/op / allocs | 190.06 / 14 | 188.60 / 33 | 186.88 / 7 |
| Lua action, мкс/op / allocs | 275.58 / 1230 | 311.14 / 1390 | 224.35 / 509 |
| Lua action + Draw, мкс/op / allocs | 658.66 / 1336 | 703.19 / 1546 | 640.57 / 637 |
| Sparse retained patch p95, 4 000 leaves | 12.52 мс | 12.10 мс | 11.81 мс |
| Dense retained replace p95, 4 000 leaves | 14.57 мс | 14.18 мс | 14.31 мс |
| LoadView + Close p95, 4 000 leaves | 11.38 мс | 10.31 мс | 10.23 мс |
| Stripped CLI, байт | 6 062 240 | 6 135 968 | 6 148 256 |

Sparse 4 000 вернулся с 6 424 944 B/op / 24 308 allocs/op на теге к 5 395 600 B/op / 24 159 allocs/op v0.3.3. Полные 17 рядов на каждом срезе — в raw логах. Idle heap/wakeups, failed-action tail, stream/scroll/reload/IPC soak и native latency по требованиям нового плана не подтверждены. Изменение бинарника (+0.20% к v0.4.0) измерено после sandbox fix.

Десять перемежающихся запусков CLI `--check`: медиана wall 8.73 / 9.44 / 8.66 мс, peak RSS 17 488 / 16 594 / 16 582 КиБ. Отдельно по одному 5-секундному Linux PTY окну для статического Lua Text с watcher: 0 дополнительных CPU ticks при 100 ticks/s во всех трёх случаях, конечный RSS 11 804 / 11 660 / 13 500 КиБ. Это +15.8% к тегу в одном окне: требует повторного профилирования RSS/heap, не доказанная регрессия и не PASS. Прямые wakeups, отдельный idle без watcher и длительная стабильность не измерены.

Для native запуска: использовать этот же кандидат, `go test -count=1 -timeout=90s ./...`, `go test -race -count=1 -timeout=90s ./...` с включённым CGO (`$env:CGO_ENABLED='1'` в PowerShell), `go vet ./...`, `go run ./cmd/lugotui --check`. На Windows отдельно подтвердить security/lifecycle named pipe и реальную консоль; на macOS — Unix socket lifecycle, реальный PTY с resize/reload и clipboard fallback. Сохранить ОС, архитектуру, версию Go, логи и идентификатор diff; кросс-архивы отдельно.

## S04 — состояние релиза

**PATCH-015:** документация обновлена для одного кеша и границ совместимости; новый отчёт отделён от истории. **PATCH-016:** после первоначального локального прохода кандидат отправлен только в разрешённую ветку `ci/v0.4.1-validation`. Обязательный `NOT_RUN` или FAIL не допускает тег и публикацию.

Финальные Linux gates: `go mod verify`, `go test -count=1 -timeout=90s ./...` (420 PASS тестов/подтестов в 19 пакетах), `go test -race -count=1 -timeout=90s ./...`, `go vet ./...`, Go 1.24 `CGO_ENABLED=0` build/test/vet, `git diff --check`, `qed check --compact` (`OK (0 violations)`). `make check` прошёл до исправления sandbox; после него повторены headless `--check`, sandbox headless и PTY. Пять fuzz-targets прошли 2-секундные smoke runs, не soak. У трёх CLI `--snapshot` SHA-256 идентичен: `36e021a99cea8d67d8b948651ed2b33c7e082d31bb94f6e05c2849f2390fad88`. Local release dry build создал шесть архивов, суммы сверены; извлечённый Linux amd64 бинарник показал `lugotui 0.4.1-rc.1`. Это не подпись и не native execution на остальных платформах.

Сырые данные первоначального локального прохода сохранены вне `/tmp`: `/home/vintlgvard/.local/state/lugotui/audit-0.4.1.XPToyJ/`. Там входящий и итоговый diff, untracked fixtures, `*-api.json` и генератор `api.go`, benchmark distributions, Red/Green логи, downstream и checksum manifest. SHA-256 `9cf32af4a117778f962604906f6cdc9ad770033bf8df56577397fbf2c2bafee3` идентифицирует исходный инвентарь файлов, а не новые CI-кандидаты.

## Продолжение: профилирование и нативная CI

- **Idle RSS:** десять перемежающихся Linux PTY процессов на версию, одинаковая Lua-сцена с file watcher, измерение через две секунды после первого кадра. v0.3.3: медиана 11 656 КиБ (9 628–11 796); v0.4.0: 13 624 (11 596–13 964); кандидат: 13 522 (11 472–13 716, −0.75% к тегу). Все 30 окон: 0 CPU ticks при 100 ticks/s. Это разрешение счётчика, не доказательство отсутствия wakeups. Первоначальные +15.8% не воспроизвелись.
- **Heap:** отдельный воспроизводимый `idleheap.go` с `runtime.MemProfileRate=1`, simulation screen, Go retained, Lua source и Lua file, 5 запусков на срез и режим. Для Lua file медиана retained `HeapAlloc` после GC — 1 570 832 → 1 574 040 байт (тег → кандидат, +0.20%), RSS после GC 14 856 → 14 884 КиБ (+0.19%). После GC Go-only и Lua-source тоже в пределах +0.3% по heap. `pprof -top -inuse_space -base` не находит нового крупного runtime allocation owner; изменение под профилировщиком около 10.4 KiB главным образом в `runtime.allocm`. Неподтверждённое расхождение RSS не исправлялось наугад.
- **Новые Red/Green:** Windows `-race` на CI `47084171100` показал nil dereference в обёртке `x/sys/windows.ReadFile` (race instrumentation разыменовывает выходной параметр). Для read и write передаётся ненулевой счётчик; результат по-прежнему определяется `GetOverlappedResult`. Нативные Windows amd64 с race и arm64 без недоступного race прошли на `11842e6`. Проверки включают named pipe request/reply, DACL действующего объекта, его shutdown, настоящий ConPTY, resize и восстановление режима консоли.
- **Scheduler:** на Linux CI обнаружен ложный `32 task limit reached`: завершившийся callback учитывался как running до выхода из доставки результата. `TestCompletionReleasesRunningSlotWhenResultsQueueIsFull` красный на v0.4.0 и зелёный после перемещения decrement до публикации; 100 race повторов прошли. Pending-учёт и отмена не изменены.
- **Проверки CI:** первые выпуски выявили CRLF в generated catalog на Windows, нормализацию generic-all к file-all в DACL и обрезку диагностической строки в узком PTY. Контент каталога удерживается в LF, проверка DACL учитывает отображение mask ядром, ширины PTY хватает для полного текста ошибки. `TestWithHandlersIsolatesCallerMap` теперь ждёт callback перед `Quit`, а не полагается на планирование. Проверки не отключены.
- **Безопасность:** повторный `govulncheck@v1.9.0` не нашёл достижимых уязвимостей; три записи в графе зависимостей без обнаруженного вызова. Пакеты и IPC v1 не расширены.
- **Soak:** первый 900-секундный Linux PTY/Unix IPC прогон: 17 959 сообщений, 179 reload, 448 resize, p50/p95 IPC message 0.402/0.541 мс, точное termios и удаление сокета после Ctrl+Q. Повтор идёт после scheduler/Windows fixes. Отдельный 180-секундный `-race` scheduler soak после исправления: 29 531 reload, 236 248 успешных callbacks и 29 531 отменённый callback; stale completion не менял модель нового runtime.
- **Downstream:** повтор обнаружил редкий `event queue full` в другом тесте Goluam (`TestLugoTUIv032NodeOnPasteWorks`). В 1000 целевых повторов он воспроизвёлся 2 раза на v0.4.0 и 3 на кандидате. Тест без барьера посылает burst в simulation screen tcell с очередью из 10 событий. Это уже существующая флаки-граница теста, не новая ошибка paste API. Основной paste assertion по числу Lua-render остаётся downstream-specific, как описано в PATCH-014.

### Исторические карточки

Оригиналы `Audit-0.4.0.md` и прежнего `task.md` найдены в локальном архиве рабочего стола. Контрольные суммы: `749cccd6fb63971de67f4a9bfad9c2ced4718e84416a46a619ad6300051247d2` и `788631730af90ffab6a98ae89d469aefe0cca25aaea9e9d862d797169d7a41d3`. История не изменялась. Диапазоны ниже охватывают все 40 карточек; `DEFERRED` не означает исправление.

| TASK | Решение / доказательства |
|---|---|
| 001–005 | `VERIFIED_EXISTING`: `TestTreeShapeLimitsBeforeClone`, `TestSetAndUpdateRollbackPreservesCursorAndAnchor`, `TestOracleAtomicUpdateInsideAction`, `TestActionRollbackRestoresMutatedWidgetState`, `TestLuaTransactionRollsBackDeepTablesKeysAndUpvalues` и новые rollback-тесты. |
| 006–009 | `VERIFIED_EXISTING`: `TestRemovedInlineActionsAreUnregistered`, `TestHostEventQueueLimitEnforcedAcrossActionAndEmit`, `TestBoundEditorsSyncWithoutOnChange`, `TestBoundEditorOnChangeCannotExceedModelLimit`. |
| 010–011 | `DEFERRED`: сохранение идентичности `(id,type)` проверено; контракт переноса значения при смене binding и модельно-устойчивое закрытие reactive modal не добавлены. |
| 012–015 | `BY_DESIGN`: передача владения payload, отмена ожидания, запрет синхронного owner self-call, композиция host handlers. `TestWithHandlersIsolatesCallerMap` и `TestWithHandlersAndWithOnEventChainInAnyOrder` проверяют изоляцию и композицию, не гарантируют dedup для одинакового action. |
| 016–019 | `VERIFIED_EXISTING`: независимый reload, сохранение темы, восстановление после startup panic и первоначальный watcher stamp (`TestLowLevelReloadProducesIndependentCandidate`, `TestManagedReloadPreservesRuntimeTheme`, `TestManagedHeadlessRecoversInitialViewPanic`, `TestFileWatcherReloadsChangesMadeDuringOnReady`). |
| 020 | `BY_DESIGN`: ответ `Send` — результат действия движка; host callback errors идут в diagnostics. |
| 021–023 | `VERIFIED_EXISTING`: `TestApplyJSONRejectedInReactiveViewFuncMode`, `TestSnapshotInheritsHiddenFromAncestors`, `TestSnapshotLayoutValidInvalidatedBeforeNextDraw`. |
| 024–026 | `BY_DESIGN`: нулевая ревизия совместима с v1 decoding; lifecycle quit не обещан из IPC message; межчтений, а не абсолютный deadline. Никаких новых IPC операций. |
| 027–028 | `VERIFIED_EXISTING`: `TestInvalidateScreenForcesFullRedraw`, `TestManualLayoutUpdatesDrawCacheAndSnapshot`. |
| 029–030 | `BY_DESIGN`: одноклеточный `SetCell` (для широкого/комбинирующего текста — `Print`); лимит 32 pending, не абсолютный running cap после cooperative cancel. Отдельная гонка слота при публикации завершения исправлена. |
| 031–034 | `VERIFIED_EXISTING`: отказ `Program` sandbox control до запуска, benchmark attribution, полное clone в Commit и 1 MiB source limit сверены с тестом и документацией. |
| 035–038 | `VERIFIED_EXISTING`: `TestViewportCRLFMatchesLF`, `TestCollectionPayloadMutationIsolatedFromModelAndTree`, `TestRuntimeOnUsesReloadedRuntime`, `TestCollectionMouseIgnoresClicksBeyondRenderedPage`. |
| 039–040 | `VERIFIED_EXISTING`: `TestOracleObserverReentryAfterActionCommit`, `TestHiddenSubtreeKeymapDoesNotInterceptWithoutFocus`. |
