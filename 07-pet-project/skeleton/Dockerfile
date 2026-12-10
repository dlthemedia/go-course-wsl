# Этап 1: сборка бинарника
# Официальный образ Go на Alpine Linux
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Сначала копируем только файлы зависимостей - Docker закеширует этот слой
# и не будет скачивать библиотеки заново при каждом изменении кода
COPY go.* ./
RUN go mod download

# Копируем весь остальной код
COPY . .

# Собираем статический бинарник (без зависимостей от системных библиотек)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /shortener ./cmd/shortener/

# Этап 2: финальный образ
# distroless - образ без оболочки и пакетного менеджера, только твой бинарник
FROM gcr.io/distroless/static-debian12

COPY --from=builder /shortener /shortener

# Порт, который слушает сервис (PORT в docker-compose.yml)
EXPOSE 8080

ENTRYPOINT ["/shortener"]
