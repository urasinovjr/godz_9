# Gateway

На все API-маршруты навешен middleware `Timeout` (по умолчанию `2s`, меняется через `REQUEST_TIMEOUT`). При превышении таймаута возвращается `504 Gateway Timeout` с JSON `{"error":"превышено время ожидания запроса"}`.

## Запуск

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
export REDIS_ADDR=localhost:6379
go run .
```

Проверка малого таймаута:

```bash
REQUEST_TIMEOUT=1ms go run .
```

## Проверка через cURL

```bash
curl -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"еда","limit":1000}'

curl -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2026-11-01"}'

curl "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

## Тесты

```bash
go test -race -v ./...
```
