# Архитектура

## Цель

Один терминальный клиент для нескольких агентов и одного набора инфраструктурных
инструментов. rig не реализует модель; он реализует **обвязку**: транспорт к
агенту, протокол событий, разрешения, лог сессии и интерфейс.

Не цели этапа M0: собственная модель, сервер, маркетплейс плагинов, веб-клиент.

## Слои

```
                 cmd/rig
                    │
        ┌───────────┴───────────┐
        │                       │
      tui                    headless
        │                       │
        └─────────► harness ◄───┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
      core         policy        store
        ▲
        │
   adapters/{echo,claude,opencode,native}
```

- `internal/core` — значения, которыми обмениваются все слои: `Event`, `ToolCall`,
  `ToolResult`, `PermissionRequest`, `Usage`, `Session`. Никаких импортов из
  остального проекта.
- `internal/policy` — чистая функция `Engine.Check(tool, risk) Decision`.
  Зависит только от `core`.
- `internal/harness` — контракт адаптера, `Registry`, `Request`, `Capabilities`.
- `internal/adapters/*` — транспорт и перевод в события.
- `internal/builtin` — единственное место, где перечислены все адаптеры.
- `internal/tui`, `internal/headless` — два независимых потребителя событий.
- `internal/store` — JSONL-лог.
- `internal/config` — TOML.

TUI не импортирует адаптеры, адаптеры не импортируют TUI. Это проверяется
структурой пакетов, а не дисциплиной.

## Контракт адаптера

```go
type Adapter interface {
    Name() string
    Capabilities() Capabilities
    Run(ctx context.Context, req Request, emit func(core.Event)) error
}
```

`Run` выполняет один ход. Он обязан:

1. Эмитить `status` до первого текста.
2. Эмитить `text` по мере поступления, не собирать ответ целиком.
3. Эмитить `tool_call` до выполнения инструмента и `tool_result` после.
4. Спрашивать `Request.Approve` для вызовов, которые политика пометила как
   `RequiresApproval`, и **не выполнять** их при отказе.
5. Эмитить `usage`, если адаптер знает токены, и `done` в конце.
6. Возвращать `ctx.Err()` при отмене, а не `nil`.

`Capabilities` — не декорация: UI скрывает то, чего у адаптера нет, а реестр
может выбирать адаптер по требованиям. Сейчас флаги: `Streaming`, `Tools`,
`Permissions`, `Resume`, `MCP`.

### Как добавить адаптер

1. Создать `internal/adapters/<name>/adapter.go`.
2. Вернуть `harness.Stub` с честными `Capabilities` (как в `claude`, `opencode`,
   `native`), пока транспорта нет.
3. Заменить `Stub` на реальную структуру, реализующую `Run`.
4. Зарегистрировать в `internal/builtin/builtin.go`.
5. Прогнать `rig adapters` и `rig run -adapter <name> "…"`.
6. Записать поток событий в `testdata/` и добавить тест на перевод.

## Жизненный цикл хода

```
пользователь → TUI.submit
                    │
                    ▼
             adapter.Run(ctx, req, emit)
                    │  status / text / tool_call
                    ▼
               TUI.Update(eventMsg) ──► transcript + JSONL
                    │
                    │  policy: RequiresApproval
                    ▼
             req.Approve(ctx, req)
                    │  program.Send(approvalMsg)
                    ▼
                модалка y/a/n
                    │  Decision
                    ▼
             tool executes / denied
                    │
                    ▼
               usage, done → running=false
```

`Approve` блокируется до ответа. Отмена контекста (ctrl+c) разблокирует его
через `ctx.Done()`, поэтому адаптер не зависает на диалоге.

## Разрешения

Три режима и два списка правил. Полная таблица — `docs/permissions.md`.
Ключевое: риск назначает адаптер, решение принимает политика, подтверждение
получает человек. Сессия не может сама повысить себе режим.

## Сессии

```
$XDG_DATA_HOME/rig/sessions/<id>/
  meta.json      Session: adapter, model, workdir, created_at
  events.jsonl   по одному core.Event на строку
```

Лог пишется и в TUI, и в headless. Он не зависит от рендера: из него можно
восстановить транскрипт, посчитать usage и сделать replay. Дальше появятся
команды `rig sessions` и `rig --resume <id>`.

## Конфиг

`~/.config/rig/config.toml` (или `-config`, или `RIG_CONFIG`):

```toml
adapter = "echo"
model = ""
system_prompt = ""

[permissions]
mode = "ask"
allow = []
deny = ["aws:iam:*Delete*", "aws:organizations:*"]

[ui]
theme = "auto"

[adapters.claude]
command = "claude"
```

Отсутствующий файл не ошибка: применяются значения по умолчанию. Неизвестные
ключи игнорируются, чтобы старые конфиги не ломали новые билды.

## Headless

`rig run` — тот же `harness.Request`, но `Approve` отвечает по политике:
`read-only` и `ask` без `-yes` отказывают в том, что требует человека. Это
осознанно: CI не должен молча удалять бакеты.

## Будущий сервер

Ядро уже отделено от TUI. Сервер появится как ещё один потребитель
`harness.Adapter`: daemon держит сессии, `tui` и headless-клиенты подключаются
по локальному сокету. Меняется транспорт, не протокол событий.

## Что осознанно отложено

- Стриминг частичных tool-аргументов.
- Параллельные tool calls.
- Компакция контекста.
- Подпись и проверка плагинов.
- Сетевой транспорт.
