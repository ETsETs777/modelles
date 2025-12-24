# Быстрый старт

## 1. Установите зависимости

```bash
go mod download
```

## 2. Настройте базу данных

```bash
# Создайте базу данных
createdb gobot_monitoring

# Примените миграции
psql -d gobot_monitoring -f migrations/001_create_users_table.sql
psql -d gobot_monitoring -f migrations/002_create_monitors_table.sql
psql -d gobot_monitoring -f migrations/003_create_checks_table.sql
psql -d gobot_monitoring -f migrations/004_create_alerts_table.sql
psql -d gobot_monitoring -f migrations/005_create_ssl_certificates_table.sql
```

## 3. Создайте .env файл

Создайте файл `.env` в корне проекта:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=gobot_monitoring
DB_SSLMODE=disable

JWT_SECRET=change-me-to-random-string

SERVER_PORT=8080
```

## 4. Запустите сервер

```bash
go run cmd/server/main.go
```

## 5. Протестируйте API

### Регистрация
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Создание монитора
```bash
curl -X POST http://localhost:8080/api/v1/monitors \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"url":"https://google.com","name":"Google","interval":5}'
```

## Готово! 🎉

Сервис мониторинга запущен и готов к использованию.

