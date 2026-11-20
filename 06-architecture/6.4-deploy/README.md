# 6.4. Запуск на сервере: Docker и автоматизация

После того как сервис написан, его нужно упаковать и запустить на сервере. Docker - стандартный способ сделать это так, чтобы сервис работал одинаково везде: на твоём Mac, на сервере коллеги и в облаке.

---

## Dockerfile: инструкция по сборке образа

Образ Docker - это как "снимок" твоего приложения вместе со всем необходимым. Из образа создаётся контейнер (работающая копия).

### Многоступенчатая сборка (multi-stage build)

Наивный Dockerfile поместит в образ весь компилятор Go - это несколько гигабайт. Многоступенчатая сборка решает это: первый этап компилирует, второй берёт только бинарник.

```dockerfile
# Этап 1: сборка
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server/

# Этап 2: финальный образ
FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
```

Что происходит:
- `golang:1.23-alpine` - маленький образ с Go (alpine ≈ 5 МБ вместо 1 ГБ)
- `CGO_ENABLED=0` - статическая сборка без зависимостей от системных библиотек
- `distroless` - финальный образ без оболочки, без пакетного менеджера, только твой бинарник. Итого ≈ 10-15 МБ

### Проверь что Dockerfile работает

```bash
docker build -t my-service:latest .
docker run -p 8080:8080 my-service:latest
```

---

## docker-compose: запуск нескольких сервисов

Твой сервис часто нужен вместе с базой данных. `docker-compose.yml` описывает все сервисы и как они связаны:

```yaml
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://user:pass@db:5432/mydb
    depends_on:
      db:
        condition: service_healthy

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
      POSTGRES_DB: mydb
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U user"]
      interval: 5s
      timeout: 5s
      retries: 5
```

Запуск:
```bash
docker compose up -d       # запустить в фоне
docker compose logs -f app # смотреть логи
docker compose down        # остановить и удалить контейнеры
```

---

## GitHub Actions: автоматизация тестов и сборки

GitHub Actions - это автоматизация прямо в GitHub. Ты пишешь файл в папке `.github/workflows/`, и GitHub запускает его при каждом `git push`.

Типичный workflow для Go-проекта:
1. Запускаем тесты
2. Проверяем код линтером
3. Собираем бинарник (или Docker-образ)

Пример файла `.github/workflows/ci.yml` - он уже создан в папке `example/`.

---

## Что находится в папке example/

- `Dockerfile` - многоступенчатый, финальный образ на distroless
- `docker-compose.yml` - приложение + PostgreSQL
- `.github/workflows/ci.yml` - автоматический запуск тестов и линтера
- `.dockerignore` - файлы которые не нужно копировать в образ
