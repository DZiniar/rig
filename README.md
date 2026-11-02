# rig

Инфраструктурный harness-агент для терминала. Ядро на Go, интерфейс на
[Bubble Tea](https://github.com/charmbracelet/bubbletea). rig не привязан к одной
модели или одному агенту: он водит внешние harness'ы (Claude Code, OpenCode) и
собственный цикл через единый протокол событий.

Статус — **M0**: каркас монорепо, event-протокол, политика разрешений, TUI и
headless-режим. Рабочий адаптер пока один — `echo`; он прогоняет весь путь без
модели и сети.

## Быстрый старт

```bash
cd demo2
make build
./bin/rig                 # TUI
./bin/rig doctor          # окружение и внешние инструменты
./bin/rig adapters        # список адаптеров
./bin/rig run "hello"     # один headless-ход
```

Без конфига rig работает с настройками по умолчанию: адаптер `echo`, режим
разрешений `ask`.

## Команды

| Команда | Что делает |
| --- | --- |
| `rig [flags] [prompt…]` | TUI; аргументы становятся первым сообщением |
| `rig run [flags] <prompt>` | один ход без TUI, текстом в stdout |
| `rig doctor` | Go, конфиг, каталог сессий, внешние CLI |
| `rig adapters` | адаптеры и их capabilities |
| `rig init` | записать стартовый конфиг |
| `rig version` | версия |

Флаги: `-adapter`, `-model`, `-mode` (`read-only`, `ask`, `allow`),
`-config`, у `run` ещё `-yes` (авто-подтверждение того, что политика спросила бы).

## Что уже работает

- Полный event-поток: статусы, текст, reasoning, tool call/result, usage, done.
- Политика по риску вызова: чтение разрешено, запись спрашивает, разрушительное
  блокируется в `read-only`.
- Модальное подтверждение в TUI (`y` / `a` / `n`) и авто-отказ в headless.
- Append-only лог сессии (`events.jsonl`) и `meta.json`.
- Адаптивный layout TUI: одна колонка контента, композер растёт с вводом,
  шапка и футер ужимаются по приоритету. Тесты держат высоту и ширину кадра,
  длинные токены и узкие терминалы.
- Сглаженный поток: текст агента копится и сбрасывается на кадре анимации
  (16 fps), курсор в конце стрима мигает, спиннер и таймер идут в футере.
- `doctor` видит установленные `claude`, `opencode`, `aws`, `terraform`,
  `kubectl`, `gcloud`, `gh`.

## Документация

- [docs/architecture.md](docs/architecture.md) — слои, адаптеры, путь события.
- [docs/protocol.md](docs/protocol.md) — спецификация событий.
- [docs/permissions.md](docs/permissions.md) — риски, режимы, правила.
- [docs/roadmap.md](docs/roadmap.md) — этапы.
- [docs/adr/](docs/adr/) — принятые решения.
- [agent.md](agent.md) — паспорт проекта и соглашения.
