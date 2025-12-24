# GoBot - Сервис мониторинга сайтов и API

Сервис для мониторинга доступности веб-сайтов, проверки SSL сертификатов и отслеживания времени отклика.

## Возможности

- ✅ Мониторинг доступности сайтов
- ✅ Проверка SSL сертификатов
- ✅ Измерение времени отклика
- ✅ История проверок
- ✅ Статистика и аналитика
- ✅ Система подписок (Free, Basic, Pro)
- ✅ REST API
- ✅ JWT аутентификация

## Требования

- Go 1.21+
- PostgreSQL 12+
- Redis (опционально, для кеширования)

## Установка

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd gobot
```

2. Установите зависимости:
```bash
go mod download
```

3. Настройте базу данных:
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

4. Настройте переменные окружения:
```bash
cp .env.example .env
# Отредактируйте .env файл
```

5. Запустите сервер:
```bash
go run cmd/server/main.go
```

## API Endpoints

### Аутентификация

- `POST /api/v1/register` - Регистрация
- `POST /api/v1/login` - Вход

### Мониторы

- `POST /api/v1/monitors` - Создать монитор
- `GET /api/v1/monitors` - Список мониторов
- `GET /api/v1/monitors/:id` - Детали монитора
- `PUT /api/v1/monitors/:id` - Обновить монитор
- `DELETE /api/v1/monitors/:id` - Удалить монитор

### Проверки

- `GET /api/v1/monitors/:id/checks` - История проверок
- `GET /api/v1/monitors/:id/stats` - Статистика

## Примеры запросов

### Регистрация
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Создание монитора
```bash
curl -X POST http://localhost:8080/api/v1/monitors \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "url": "https://example.com",
    "name": "Example Site",
    "interval": 5
  }'
```

## Структура проекта

```
gobot/
├── cmd/server/          # Точка входа
├── internal/
│   ├── api/            # API handlers и routes
│   ├── config/         # Конфигурация
│   ├── database/       # Подключение к БД
│   ├── dto/            # Data Transfer Objects
│   ├── middleware/     # Middleware
│   ├── models/         # Модели данных
│   ├── repository/     # Слой доступа к данным
│   ├── service/        # Бизнес-логика
│   ├── utils/          # Утилиты
│   ├── worker/         # Фоновые задачи
│   └── logger/         # Логирование
├── migrations/         # SQL миграции
└── configs/            # Конфигурационные файлы
```

## Лицензия

MIT

