# Wallet Service

Минимальный сервис для работы с балансами кошельков. Ничего лишнего. HTTP API, очередь, воркеры, транзакции в базе. Делает то, что должен.

## Что здесь есть

- HTTP ручки для операций с балансом и получения текущего состояния.
- Worker-пул, который последовательно обрабатывает операции по одному `walletId`.
- Сервисный слой без сюрпризов: депозит, вывод, валидации.
- PostgreSQL с нормальными транзакциями и `FOR UPDATE`.
- Логи, чтобы потом разбираться, почему всё опять упало.

## Как запускать

Стартуем сервис:

```bash
docker compose up --build
```
## Переменные окружения

```yml
APP_PORT=8080

DB_HOST=db
DB_PORT=5432
DB_USER=wallet
DB_PASSWORD=wallet
DB_NAME=wallet
DB_SSLMODE=disable

WORKER_CHANNEL_SIZE=1024
WORKER_IDLE_TTL=60s
```

## API

### POST /api/v1/wallet

Тело:

```json
{
  "walletId": "uuid",
  "operationType": "DEPOSIT | WITHDRAW",
  "amount": 100
}
```

Возвращает 200, если всё прошло.

### GET /api/v1/wallet/{id}

```json
{ "balance": 123 }
```

## Тесты

```bash
go test ./... -v
```

## Структура

```go
cmd/api
tests/
internal/
  config/
  httpapi/
  worker/
  service/
  repository/
  migrations/
config.env
docker-compose.yml
Dockerfile
go.mod
go.sum
```