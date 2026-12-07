# Boilerplate учебного HTTP-сервиса

Минимальный HTTP-сервис на Go с PostgreSQL. Один сквозной пример: создание пользователя.

## Стек и архитектура

- **Go 1.27**, `net/http`, **PostgreSQL**, **pgx/v5**, миграции **goose**
- **handler** — HTTP handlers и общая работа с JSON
- **service** — бизнес-логика и валидация
- **repository** — параметризованные SQL-запросы через pgx
- **model** — модели приложения

Запрос `POST /api/v1/users`: **handler** → **service** → **repository** → **pgx** → PostgreSQL.

## Quick start

```bash
cp .env.example .env
docker compose up --build
```

Compose читает из `.env` внешний HTTP-порт и учётные данные PostgreSQL; внутри контейнера приложение всегда слушает `:8080`. `HTTP_ADDR` и `DATABASE_URL` из примера используются при запуске через `go run` на хосте.

После старта: `GET http://localhost:8080/health`, `POST http://localhost:8080/api/v1/users` (порт — `HTTP_PORT` из `.env`).

Локально (Go на хосте, БД в Docker):

```bash
docker compose up -d postgres migrate
set -a && source .env && set +a
go run ./cmd/api
```

## Миграции

Файлы: `database/migrations/`. Они копируются в образ **migrate** (`Dockerfile.migrate`). В Compose сервис **migrate** применяет их после готовности PostgreSQL; **app** стартует после успешного **migrate**.

Вручную (goose v3.24.1):

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.24.1
goose -dir database/migrations postgres "$DATABASE_URL" up
goose -dir database/migrations postgres "$DATABASE_URL" down
```

## Пример запроса

```bash
curl -s http://localhost:8080/health
curl -s -X POST http://localhost:8080/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Анна"}'
```

## Структура проекта

```text
cmd/api/                 точка входа
internal/config/         переменные окружения
internal/handler/        HTTP handlers и JSON helpers
internal/service/        бизнес-логика
internal/repository/     работа с PostgreSQL
internal/model/          модели приложения
database/migrations/     goose
```
