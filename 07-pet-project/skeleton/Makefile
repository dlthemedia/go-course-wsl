.PHONY: run test build migrate lint docker-up docker-up-all docker-down logs

# Запустить сервис локально (нужны запущенные db и redis)
run:
	go run ./cmd/shortener/

# Запустить тесты с проверкой гонок и покрытием
test:
	go test -race -cover ./...

# Собрать бинарник
build:
	go build -o bin/shortener ./cmd/shortener/

# Выполнить миграцию ещё раз (psql не нужен: запрос идёт внутри контейнера db).
# При первом старте контейнера миграция применяется сама
migrate:
	docker compose exec -T db psql -U user -d shortener -f /docker-entrypoint-initdb.d/001_create_links.sql

# Запустить линтер
lint:
	golangci-lint run ./...

# Поднять базу данных и Redis
docker-up:
	docker compose up -d db redis

# Поднять всё (включая приложение)
docker-up-all:
	docker compose up -d

# Остановить все контейнеры
docker-down:
	docker compose down

# Посмотреть логи
logs:
	docker compose logs -f app
