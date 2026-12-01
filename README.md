# ДЗ 9. Основы многопоточности в Go

Продолжение ДЗ 8. В `ledger` добавлен параллельный расчет отчета по категориям на горутинах с `sync.WaitGroup` и фоновым тикером `time.Ticker`, а в `gateway` — middleware таймаута на все HTTP-запросы.

## Что изменилось

- **Ledger (`internal/service/service.go`, `internal/repository/pg/expense.go`)**:
  - `GetReportSummary(ctx, from, to)` сначала получает список категорий за период (`SELECT DISTINCT category ...`), затем для каждой категории запускает отдельную горутину, которая считает сумму через `SumByCategoryPeriod(ctx, ...)` и пишет результат в свой элемент среза (без гонок по общей мапе).
  - Координация завершения идет через `sync.WaitGroup`.
  - На время расчета запускается фоновая горутина с `time.NewTicker(400ms)`, которая пишет в лог короткий heartbeat. По завершении расчета или при отмене контекста (`ctx.Done()`) тикер останавливается и горутина завершается.
  - Во всех SQL-запросах используются `*Context`-методы (`QueryContext`, `QueryRowContext`, `ExecContext`), так что отмена контекста прерывает запросы в PostgreSQL.
- **Gateway (`internal/api/middleware.go`, `internal/api/handlers.go`)**:
  - Добавлен middleware `Timeout`, который оборачивает все маршруты API и создает `context.WithTimeout` для каждого запроса.
  - Обновлен эндпоинт `GET /api/reports/summary`: проверяет формат дат и что `from <= to`, а при отмене/таймауте возвращает `504`.

## Эндпоинт отчета

`GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD`

Пример запроса:

```bash
curl "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

Пример ответа (`200 OK`):

```json
{
  "from": "2026-11-01",
  "to": "2026-11-30",
  "by_category": {
    "еда": 450,
    "транспорт": 250
  },
  "total": 700
}
```

Если даты не переданы, в неправильном формате или `from` позже `to`, вернется `400 Bad Request` с JSON вида `{"error":"..."}`.

## Таймауты запросов

- **Значение по умолчанию**: `2s` (константа `DefaultRequestTimeout` в `gateway/internal/api/middleware.go`).
- **Как поменять**: через переменную окружения `REQUEST_TIMEOUT` в формате Go duration, например `REQUEST_TIMEOUT=50ms` или `REQUEST_TIMEOUT=1ms`:

```bash
cd gateway
REQUEST_TIMEOUT=1ms DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable" go run .
```

- **Что вернет API при превышении таймаута**: HTTP-статус `504 Gateway Timeout` и JSON:

```json
{"error":"превышено время ожидания запроса"}
```

В логах при этом фиксируется прерывание расчета по контексту и остановка тикера.

## Тесты

```bash
cd ledger && go test -race -v ./...
cd gateway && go test -race -v ./...
```

Интеграционные тесты репозиториев с PostgreSQL:

```bash
cd ledger
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp_test?sslmode=disable" go test -race -v ./...
```
