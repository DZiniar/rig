# demo2 — rig

Второй проект рабочей папки: инфраструктурный harness-агент для терминала.
rig водит внешние агенты (Claude Code, OpenCode) и собственный цикл через
единый протокол событий, а не заменяет их.

## Суть

Пользователь работает с инфраструктурой из терминала: AWS, Terraform,
Kubernetes, shell. rig даёт один TUI, одну модель разрешений и один лог сессии
независимо от того, какой агент выполняет ход. Адаптеры подключаются как
модули, ядро о них не знает.

Ориентир по зрелости: каркас как у opencode/pi/hermes, но фокус на облачных и
инфраструктурных операциях, а не только на редактировании кода.

## Стек

| Задача | Решение |
| --- | --- |
| Язык | Go 1.25 |
| TUI | Bubble Tea v1 (`bubbletea`), Lip Gloss, Bubbles (`viewport`, `textarea`, `spinner`) |
| Конфиг | TOML (`BurntSushi/toml`) |
| Хранение | JSONL-файлы, без БД на этом этапе |
| Логи | `log/slog` — когда появится |
| Внешние агенты | subprocess / HTTP / ACP через адаптеры |

Внешних зависимостей сверх этого списка не добавляем без согласования.

## Ключевые решения

- **Один бинарник, ядро отдельно от TUI.** `internal/core` + `internal/harness`
  не импортируют Bubble Tea. TUI — потребитель событий. Когда понадобится
  сервер, он станет ещё одним потребителем, а не переписыванием ядра.
  ADR: `docs/adr/0001-single-binary-core-and-tui.md`.
- **Адаптеры за event-протоколом.** Ядро знает интерфейс `harness.Adapter`:
  `Name`, `Capabilities`, `Run(ctx, request, emit)`. Всё, что делает агент,
  приходит как `core.Event`. TUI не импортирует конкретный адаптер.
  ADR: `docs/adr/0002-adapters-over-event-protocol.md`.
- **Разрешения по риску, а не по имени инструмента.** Каждый tool call несёт
  `Risk` (`read`, `write`, `destructive`). Режим сессии (`read-only`, `ask`,
  `allow`) и списки `allow`/`deny` решают, что делать. Неизвестный режим
  закрывается, а не открывается. ADR: `docs/adr/0003-permissions-by-risk.md`.
- **Подтверждение — callback, а не отдельный шина.** Адаптер вызывает
  `Request.Approve` и блокируется. TUI показывает модалку и отвечает через
  канал; headless отвечает по политике. Поэтому адаптеру не нужно знать, кто
  перед ним.
- **Сессия — append-only JSONL.** `events.jsonl` пишется по одному событию на
  строку, `meta.json` хранит адаптер, модель, рабочий каталог и время. Это
  основа для replay и `--resume` в следующих этапах.
- **`echo` — эталонный адаптер.** Он есть в каждом билде и не требует ключей.
  Любое изменение протокола проверяется на нём: он проходит статусы, текст,
  tool call, approval и usage.
- **Headless по умолчанию отказывает.** `rig run` не подтверждает то, что
  политика пометила как требующее человека; для автоматизации есть явный
  `-yes`.

## Структура

```
cmd/rig/                 точка входа, подкоманды, doctor
internal/core/           Event, ToolCall, Usage, Session — общий язык
internal/harness/        интерфейс Adapter, Registry, Stub
internal/adapters/echo/  эталонный адаптер (без модели)
internal/adapters/claude/    заготовка Claude Code (stream-json)
internal/adapters/opencode/  заготовка OpenCode (server/ACP)
internal/adapters/native/    заготовка собственного цикла
internal/builtin/        сборка реестра адаптеров
internal/policy/         режимы, риски, allow/deny
internal/config/         TOML-конфиг и значения по умолчанию
internal/store/          JSONL-сессии
internal/headless/       `rig run`
internal/tui/            Bubble Tea: model, update, view, styles
internal/version/        версия для ldflags
docs/                    архитектура, протокол, разрешения, roadmap, ADR
```

## Соглашения

- Документация и комментарии в коде — по-английски в коде, документация
  проекта — по-русски (как в остальной рабочей папке). Пользовательские строки
  TUI — по-английски.
- Пакеты не импортируют друг друга по кругу. Направление зависимостей:
  `cmd → tui/headless → harness → core`, `harness → policy → core`,
  `builtin → adapters → harness`.
- Новый адаптер — новый пакет в `internal/adapters/<name>` и одна строка в
  `internal/builtin`. Ядро и TUI не меняются.
- Любое изменение протокола — одновременно в `internal/core`, `docs/protocol.md`
  и в `echo`.
- Тесты обязательны для политики и для рендера TUI; адаптеры тестируются на
  записанных событиях.
- Коммиты — Conventional Commits, репозиторий — корень `workfinding`.
