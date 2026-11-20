# 6.1. Стандартная структура Go-проекта

Когда проект вырастает из одного файла `main.go`, возникает вопрос: куда класть код? В Go есть негласный стандарт структуры папок - [golang-standards/project-layout](https://github.com/golang-standards/project-layout). Его придерживаются большинство Open Source проектов на Go.

Это не обязательное правило, но следование ему делает проект понятным для любого Go-разработчика.

---

## Основные папки

### `/cmd`

Здесь живут точки входа (файлы `main.go`) твоих программ.

Если у тебя один сервис - папка `/cmd/myapp/main.go`.
Если несколько программ в одном репозитории - `/cmd/server/main.go`, `/cmd/worker/main.go` и т.д.

Зачем: весь "стартовый" код в одном месте, а вся логика - глубже в `/internal`.

### `/internal`

Весь основной код приложения. Папка `internal` - это особое слово в Go: пакеты из неё нельзя импортировать из других репозиториев. Это защита: твои внутренние детали остаются внутренними.

Типичное содержимое:
```
internal/
├── domain/       - базовые типы (User, Order, Product)
├── service/      - бизнес-логика (UserService, OrderService)
├── repository/   - работа с базой данных
└── handler/      - обработчики HTTP-запросов
```

### `/pkg`

Код, который можно переиспользовать в других проектах или открыть публично. Если не уверен - кладь в `/internal`.

Примеры: утилиты для работы с временем, универсальный HTTP-клиент, обёртки над библиотеками.

### `/api`

Описания интерфейсов: Protobuf-файлы, схемы для документации API, файлы OpenAPI.

### `/migrations`

Файлы для изменения структуры базы данных. Называются по порядку: `001_create_users.sql`, `002_add_email.sql` и т.д.

### `/configs`

Файлы конфигурации: примеры `.env`, шаблоны настроек.

### `/docs`

Документация проекта.

---

## Пример структуры реального сервиса

```
my-service/
├── cmd/
│   └── server/
│       └── main.go          ← точка входа
├── internal/
│   ├── domain/
│   │   └── user.go          ← тип User и методы на нём
│   ├── service/
│   │   └── user_service.go  ← бизнес-логика
│   ├── repository/
│   │   └── user_repo.go     ← работа с базой данных
│   └── handler/
│       └── user_handler.go  ← HTTP-обработчики
├── pkg/
│   └── config/
│       └── config.go        ← загрузка конфига
├── migrations/
│   └── 001_create_users.sql
├── api/
│   └── openapi.yaml
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

---

## Makefile: удобные команды

`Makefile` - это файл с готовыми командами. Вместо длинной команды ты пишешь `make run` или `make test`.

```makefile
.PHONY: run test lint build

run:
	go run ./cmd/server/...

test:
	go test -race ./...

lint:
	golangci-lint run ./...

build:
	go build -o bin/server ./cmd/server/...
```

---

## Пример скелета проекта

В папке `example/` находится готовый скелет сервиса - посмотри как организованы файлы и как они связаны между собой.

```bash
cd example
cat cmd/server/main.go
cat internal/service/user_service.go
```

---

## Задание

Создай вручную структуру нового проекта `my-blog-service`:

1. Инициализируй модуль: `go mod init github.com/yourname/my-blog-service`
2. Создай папки: `cmd/server/`, `internal/domain/`, `internal/service/`, `internal/repository/`
3. Напиши тип `Post` в `internal/domain/post.go` с полями: `ID int`, `Title string`, `Body string`
4. Создай `cmd/server/main.go` который просто печатает `"Сервер запущен"`
5. Запусти: `go run ./cmd/server/`
