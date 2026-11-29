# VaultFS

Простой файловый менеджер на Go + PostgreSQL.

## Структура

```
cmd/server/          точка входа, wiring зависимостей
internal/
  config/            конфигурация из env
  db/                подключение к Postgres
  models/            сущности
  repository/        SQL-доступ к данным
  session/           in-memory токены
  storage/           файлы на диске
  service/           бизнес-логика
  handler/           HTTP-слой (handlers, middleware, router)
migrations/          схема БД
```

## Запуск

```bash
docker compose up -d
go run ./cmd/server
```

Переменные окружения (опционально):

| Переменная     | По умолчанию |
|----------------|--------------|
| `ADDR`         | `:8080` |
| `DATABASE_URL` | `postgres://vaultfs:vaultfs@localhost:5432/vaultfs?sslmode=disable` |
| `UPLOAD_DIR`   | `uploads` |

## API

```bash
# регистрация
curl -s -X POST http://localhost:8080/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret"}'

# вход
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret"}' | jq -r .token)

# загрузка
curl -s -X POST http://localhost:8080/files \
  -H "Authorization: Bearer $TOKEN" \
  -F file=@./photo.jpg

# список
curl -s http://localhost:8080/files -H "Authorization: Bearer $TOKEN"

# скачать
curl -OJ http://localhost:8080/files/1 -H "Authorization: Bearer $TOKEN"

# удалить
curl -s -X DELETE http://localhost:8080/files/1 -H "Authorization: Bearer $TOKEN"
```

## Заметки v1

- id последовательные (`SERIAL`)
- пароль хранится как есть (plaintext)
- имя файла на диске = имя от клиента (`uploads/<filename>`)
- сессия: токен в памяти процесса
