# Ledger

Слой бизнес-логики считает сводный отчет по расходам конкурентно: получает список категорий за период и запускает по горутине на категорию (`sync.WaitGroup`). Параллельно работает фоновый `time.Ticker` (раз в 400 мс), который пишет в лог прогресс и останавливается при завершении или отмене `ctx`.

## База, Redis и миграции

```bash
docker run -d --name cashcraft-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=cashapp -p 5432:5432 postgres:16-alpine
docker run -d --name cashcraft-redis -p 6379:6379 redis:7-alpine
go install github.com/pressly/goose/v3/cmd/goose@latest
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
goose -dir ./migrations postgres "$DATABASE_URL" up
```

## Запуск

```bash
go run ./cmd
```

## Тесты

```bash
go test -race -v ./...
```

С базой:

```bash
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp_test?sslmode=disable" go test -race -v ./...
```
