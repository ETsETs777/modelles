# Инструкция по настройке и запуску

## Быстрый старт

### 1. Установка зависимостей

```bash
# Установите Go 1.21 или выше
# Установите PostgreSQL
# (Опционально) Установите Redis

# Установите зависимости проекта
go mod download
```

### 2. Настройка базы данных

```bash
# Создайте базу данных
createdb gobot_monitoring

# Или через psql
psql -U postgres
CREATE DATABASE gobot_monitoring;
\q
```

### 3. Применение миграций

```bash
# Вариант 1: Через Makefile
make migrate

# Вариант 2: Вручную
psql -d gobot_monitoring -f migrations/001_create_users_table.sql
psql -d gobot_monitoring -f migrations/002_create_monitors_table.sql
psql -d gobot_monitoring -f migrations/003_create_checks_table.sql
psql -d gobot_monitoring -f migrations/004_create_alerts_table.sql
psql -d gobot_monitoring -f migrations/005_create_ssl_certificates_table.sql
```

### 4. Настройка переменных окружения

Создайте файл `.env` на основе `.env.example`:

```bash
cp .env.example .env
```

Отредактируйте `.env` файл с вашими настройками:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=gobot_monitoring

# JWT Secret (измените на случайную строку!)
JWT_SECRET=your-very-secret-key-change-me

# Server
SERVER_PORT=8080
```

### 5. Запуск приложения

```bash
# Вариант 1: Через Makefile
make run

# Вариант 2: Напрямую
go run cmd/server/main.go
```

Сервер запустится на `http://localhost:8080`

## Тестирование API

### Регистрация пользователя

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

Ответ:
```json
{
  "user": {
    "id": 1,
    "email": "test@example.com",
    "plan": "free",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Вход

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Создание монитора

```bash
curl -X POST http://localhost:8080/api/v1/monitors \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "url": "https://google.com",
    "name": "Google",
    "interval": 5
  }'
```

### Получение списка мониторов

```bash
curl -X GET http://localhost:8080/api/v1/monitors \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Получение статистики

```bash
curl -X GET http://localhost:8080/api/v1/monitors/1/stats \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Структура проекта

```
gobot/
├── cmd/server/main.go          # Точка входа
├── internal/
│   ├── api/                    # API handlers
│   ├── config/                 # Конфигурация
│   ├── database/               # Подключения к БД
│   ├── dto/                    # DTO для запросов/ответов
│   ├── middleware/             # Middleware
│   ├── models/                 # Модели данных
│   ├── repository/             # Слой доступа к данным
│   ├── service/                # Бизнес-логика
│   ├── utils/                  # Утилиты
│   ├── worker/                 # Фоновые задачи
│   └── logger/                 # Логирование
├── migrations/                 # SQL миграции
├── configs/                    # Конфигурационные файлы
├── go.mod                      # Go модуль
├── Makefile                    # Команды для разработки
└── README.md                   # Документация
```

## Тарифные планы

- **Free**: 5 мониторов, проверка каждые 15 минут
- **Basic**: 20 мониторов, проверка каждые 5 минут
- **Pro**: 100 мониторов, проверка каждую минуту

## Troubleshooting

### Ошибка подключения к PostgreSQL

Убедитесь, что:
- PostgreSQL запущен
- Правильно указаны DB_HOST, DB_PORT, DB_USER, DB_PASSWORD в .env
- База данных создана

### Ошибка подключения к Redis

Redis опционален. Если он не запущен, приложение продолжит работу без кеширования.

### Порт уже занят

Измените SERVER_PORT в .env файле на другой порт.

## Следующие шаги

После запуска MVP можно добавить:
- Email уведомления
- Webhook уведомления
- Расширенную аналитику
- Public status pages
- Интеграции (Slack, Telegram)

