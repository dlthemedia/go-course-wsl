# 7. Финальный проект: Сервис сокращения ссылок

Это твой первый полноценный проект на Go. Ты применишь всё что изучил: чистую архитектуру, работу с базой данных, кеширование, тесты и запуск через Docker.

---

## Что нужно сделать

Написать сервис, который:
1. Принимает длинную ссылку: `https://очень-длинный-адрес.com/страница`
2. Возвращает короткую: `http://localhost:8080/abc123`
3. При переходе по короткой - перенаправляет на длинную

Такие сервисы используются везде: bit.ly, t.co (Twitter), vk.cc.

---

## Технические требования

| Что | Чем |
|-----|-----|
| Язык | Go 1.23+ |
| База данных | PostgreSQL через `pgx` + `sqlc` (типобезопасные запросы) |
| Кеш | Redis (быстрый доступ к популярным ссылкам) |
| Покрытие тестами | > 60% |
| Запуск | `docker compose up` - поднять всё одной командой |
| Архитектура | Чистая: domain > repository > service > handler |

---

## Схема базы данных

```sql
CREATE TABLE links (
    id         SERIAL PRIMARY KEY,
    short_code VARCHAR(10) NOT NULL UNIQUE,  -- короткий код (abc123)
    long_url   TEXT NOT NULL,                 -- оригинальная длинная ссылка
    clicks     INT NOT NULL DEFAULT 0,        -- счётчик переходов
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

---

## Программный интерфейс (API)

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/shorten` | Создать короткую ссылку |
| `GET` | `/{code}` | Перейти по короткой ссылке (перенаправление) |
| `GET` | `/stats/{code}` | Статистика по ссылке (количество переходов) |

**Пример запроса** (создание ссылки):
```json
POST /shorten
{"url": "https://golang.org/doc/effective_go"}

Ответ:
{"short_url": "http://localhost:8080/x7k2mN"}
```

---

## Структура проекта

Заготовка уже создана в папке `skeleton/`. Посмотри на неё - там пустые файлы с комментариями TODO, которые объясняют что нужно реализовать.

```
skeleton/
├── cmd/shortener/main.go         ← точка входа
├── internal/
│   ├── domain/link.go            ← тип Link, валидация
│   ├── repository/link_repo.go   ← работа с PostgreSQL
│   ├── service/link_service.go   ← бизнес-логика
│   └── handler/link_handler.go   ← HTTP-обработчики
├── pkg/
│   ├── config/config.go          ← загрузка конфига из .env
│   └── cache/redis.go            ← работа с Redis
├── migrations/
│   └── 001_create_links.sql      ← создание таблицы
├── docker-compose.yml            ← PostgreSQL + Redis + приложение
├── Makefile                      ← команды run, test, migrate
└── go.mod
```

---

## С чего начать

### Шаг 1. Запусти базу данных и Redis
```bash
cd skeleton
docker compose up -d db redis
```

### Шаг 2. Применни миграцию
```bash
make migrate
```

### Шаг 3. Реализуй по порядку
1. `domain/link.go` - тип `Link` и функция генерации кода
2. `repository/link_repo.go` - сохранение и поиск в PostgreSQL
3. `service/link_service.go` - бизнес-логика (сократить, найти, счётчик)
4. `handler/link_handler.go` - HTTP-обработчики
5. `pkg/cache/redis.go` - кеширование популярных ссылок

### Шаг 4. Запусти и проверь через Postman
```bash
make run
```

---

## Полезные библиотеки

- `pgx/v5` - драйвер PostgreSQL: `go get github.com/jackc/pgx/v5`
- `go-redis/v9` - клиент Redis: `go get github.com/redis/go-redis/v9`

---

## Как проверить что всё работает

```bash
# Создать ссылку
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://golang.org"}'

# Перейти по короткой ссылке (должно перенаправить)
curl -L http://localhost:8080/КОРОТКИЙ_КОД

# Статистика
curl http://localhost:8080/stats/КОРОТКИЙ_КОД
```
