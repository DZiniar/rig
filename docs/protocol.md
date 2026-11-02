# Протокол событий

Единственный формат, который пересекает границу адаптера. Версия схемы —
`v1`, менять поля можно только обратносовместимо; новые `kind` добавляются с
обработкой по умолчанию в потребителях.

```go
type Event struct {
    Kind       Kind
    At         time.Time
    Text       string
    Status     string
    Tool       *ToolCall
    Result     *ToolResult
    Usage      *Usage
    Permission *PermissionRequest
    Error      string
}
```

## Виды событий

| `kind` | Кто шлёт | Обязательные поля | Смысл |
| --- | --- | --- | --- |
| `status` | адаптер | `status` | Что делает агент: `thinking`, `inspecting identity`, `calling tool` |
| `text` | адаптер | `text` | Кусок ответа. Склеивается в порядке прихода |
| `reasoning` | адаптер | `text` | Рассуждение или служебная заметка, показывается приглушённо |
| `tool_call` | адаптер | `tool.name` | Модель просит выполнить инструмент |
| `tool_result` | адаптер | `result.ok` | Результат; `output` — человекочитаемый текст |
| `permission` | адаптер | `permission.tool`, `risk` | Запрос подтверждения; UI отвечает через callback, событие остаётся в логе |
| `usage` | адаптер | `usage.*_tokens` | Расход за ход; суммируется потребителем |
| `error` | адаптер / ядро | `error` | Ошибка хода; не заменяет `done` |
| `done` | адаптер | — | Ход завершён успешно |

## Порядок

Гарантии для одного хода:

1. `status` приходит до первого `text`.
2. `tool_call` приходит до `tool_result` с тем же `tool.id`.
3. `permission` для вызова приходит после `tool_call` этого вызова и до его
   `tool_result`.
4. `done` или `error` — последнее событие.
5. `usage` — до `done`.

Потребитель не должен падать на неизвестном `kind`: он логирует событие и
продолжает. Это позволяет добавлять виды событий без синхронного обновления
всех клиентов.

## JSON

```json
{"kind":"tool_call","at":"2026-12-04T12:00:00Z","tool":{"id":"call-2","name":"aws.s3.delete-bucket","input":{"bucket":"rig-demo-logs","force":true}}}
{"kind":"permission","at":"2026-12-04T12:00:00Z","permission":{"id":"call-2","tool":"aws.s3.delete-bucket","summary":"aws s3 delete-bucket bucket=rig-demo-logs force=true","risk":"destructive"}}
{"kind":"tool_result","at":"2026-12-04T12:00:00Z","result":{"id":"call-2","name":"aws.s3.delete-bucket","ok":false,"output":"denied by user"}}
```

`events.jsonl` — ровно эти объекты, по одному на строку, без обёртки.

## Маппинг внешних агентов

| Источник | В события |
| --- | --- |
| Claude Code `stream-json` (`assistant`, `content_block_delta`) | `text` / `reasoning` |
| Claude Code `tool_use` | `tool_call` |
| Claude Code `tool_result` | `tool_result` |
| `result` с `usage` | `usage` + `done` |
| OpenCode server events / ACP `session/update` | то же, через `kind`-маппинг |
| Собственный цикл `native` | напрямую |

Правило: адаптер не придумывает новые поля, он переводит в существующие. Если
данных не хватает — расширяется `core`, а не адаптер.

## Идентификаторы

- `tool.id` уникален в пределах хода; нужен, чтобы склеить call и result.
- `session.id` — `<UTC timestamp>-<6 hex>`, сортируется по времени.
- `permission.id` равен `tool.id` вызова, к которому относится.
