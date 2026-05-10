# Bank Service REST API

## Структура проекта

- `cmd/server` — входная точка приложения.
- `internal/models` — доменные модели и валидации.
- `internal/repository` — SQL-репозитории и транзакции.
- `internal/service` — бизнес-логика.
- `internal/transport/http/handlers` — HTTP-обработчики.
- `internal/transport/http/middleware` — JWT middleware.
- `internal/transport/http/router` — маршруты.
- `internal/integrations` — внешние интеграции (CBR, SMTP).
- `internal/security` — хеширование и HMAC/PGP-утилиты.
- `internal/scheduler` — запуск фонового шедулера.
- `migrations` — SQL-миграции.

## Сборка

Проверить, что весь код компилируется:

```bash
go build ./...
```

Собрать бинарник сервера (файл `bin/server` в корне проекта):

```bash
mkdir -p bin
go build -o bin/server ./cmd/server
```

Запуск собранного приложения (нужны те же переменные окружения, что и при `go run`):

```bash
./bin/server
```

## Быстрый запуск

### 1) Подготовить БД

Создайте PostgreSQL-базу `bank`

```bash
docker run --name pg-bank \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=bank \
  -p 5432:5432 \
  -d postgres:17
```

Проверьте, что БД доступна:

```bash
pg_isready -h localhost -p 5432
```

Примените миграцию:

```bash
psql "postgres://postgres:postgres@localhost:5432/bank?sslmode=disable" -f migrations/001_init.sql
```

### 2) Установить зависимости

```bash
go mod tidy
```

### 3) Настроить переменные окружения

```bash
cp .env.example .env
```

### 4) Запустить сервер

```bash
go run ./cmd/server
```

Либо после [сборки](#сборка): `./bin/server`.

### Минимальный сценарий через curl

```bash
# регистрация
curl -s -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"email":"u@example.com","username":"user123","password":"secret123"}'

# вход и сохранение токена (пример; подставьте свой ответ)
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"u@example.com","password":"secret123"}' | jq -r .token)

# создать счёт
curl -s -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"name":"Основной"}'
```

Если `jq` не установлен, скопируйте `token` из ответа `POST /login` вручную в переменную `TOKEN`.

## Тестирование кода

### Проверка API

Файл **`api-test.http`**:

1. Запустите сервер: `go run ./cmd/server`.
2. При необходимости смените в начале файла `@email` / `@username` (если пользователь уже есть в БД).
3. Для удобства тестирования сделан файл **api-test.http**
в нем автоматически подставляются ответы в переменные. Таким образом можно тестировать запросы по очереди
## Тестирование email-уведомлений (SMTP)

Локальная проверка через MailHog.

### 1) Поднять MailHog

```bash
docker run --name mailhog -d -p 1025:1025 -p 8025:8025 mailhog/mailhog
```

Проверить контейнер:

```bash
docker ps | grep mailhog
```

### 2) Настроить SMTP в `.env`

```dotenv
SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_USER=
SMTP_PASS=
```

`SMTP_USER` и `SMTP_PASS` для MailHog можно оставить пустыми.

### 3) Перезапустить сервер

```bash
go run ./cmd/server
```

Сервер подхватывает `.env` при старте (`godotenv`).

#### 4) Вызвать ручку, которая шлет письмо

Например, пополнение счета:

```bash
curl -X POST http://localhost:8080/accounts/1/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":100}'
```

#### 5) Проверить письмо в интерфейсе MailHog

Откройте:

`http://localhost:8025`

Новое письмо появится в списке входящих.
