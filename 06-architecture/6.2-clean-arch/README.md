# 6.2. Чистая архитектура и внедрение зависимостей

Чистая архитектура - это способ организовать код так, чтобы бизнес-логика не зависела от деталей: базы данных, фреймворка или протокола. Если завтра захочешь сменить PostgreSQL на MongoDB - меняешь только один слой.

---

## Три слоя и направление зависимостей

```mermaid
flowchart TD
    Client[HTTP-клиент] --> H
    H["Handler\nHTTP-запросы"] -->|"интерфейс UserService"| S
    S["Service\nбизнес-логика"] -->|"интерфейс UserRepository"| R
    R["PostgresRepository\nреализует интерфейс"] --> DB[(БД)]
    D["Domain\nUser, Order, ..."] -.-> H
    D -.-> S
    D -.-> R
```

**Правило**: зависимости направлены вниз. Repository не знает о Service, Service не знает о Handler. Никогда наоборот.

---

## Схема: что от чего зависит

```mermaid
flowchart TD
    M["main.go\n(знает конкретные типы)"]
    M -->|"создаёт"| PR["PostgresUserRepository\nреализует UserRepository"]
    PR -->|"передаётся как интерфейс"| US["UserService(repo UserRepository)"]
    US -->|"передаётся как интерфейс"| UH["UserHandler(svc UserServiceIface)"]
```

Только `main.go` знает про конкретные типы. Все остальные слои работают через интерфейсы.

---

## Жизненный цикл запроса

```mermaid
sequenceDiagram
    participant C as Client
    participant H as UserHandler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>H: POST /users
    H->>S: CreateUser(ctx, name, email)
    S->>R: Save(ctx, user)
    R->>DB: INSERT
    DB-->>R: id=42
    R-->>S: domain.User{ID:42}
    S-->>H: domain.User{ID:42}
    H-->>C: 201 Created {"id":42}
```

---

## Структура пакетов

```
internal/
├── domain/
│   └── user.go          ← тип User, ошибки ErrNotFound, ErrAlreadyExists
├── repository/
│   ├── user_repository.go   ← interface UserRepository
│   └── postgres/
│       └── user_repo.go     ← реализация для PostgreSQL
├── service/
│   ├── user_service.go      ← interface UserServiceIface
│   └── user_service_impl.go ← реализация бизнес-логики
└── handler/
    └── user_handler.go      ← HTTP handler, знает только UserServiceIface

cmd/
└── server/
    └── main.go              ← собирает всё вместе (composition root)
```

---

## Интерфейсы: ключ к независимости

Вместо того чтобы Service напрямую использовал конкретный `PostgresRepository`, он работает через интерфейс:

```go
// Интерфейс в пакете repository - как на схеме выше
type UserRepository interface {
    Save(user domain.User) (domain.User, error)
    FindByID(id int) (domain.User, error)
    FindAll() ([]domain.User, error)
}

type UserService struct {
    repo UserRepository // зависимость через интерфейс, не конкретный тип
}
```

Теперь Service не знает и не хочет знать: это PostgreSQL, MySQL или хранение в памяти. Это позволяет:
- Легко менять реализацию (переехать с одной базы на другую)
- Писать тесты с подменной реализацией

В Go интерфейс часто объявляют на стороне потребителя - в пакете `service`, рядом с кодом, который ему следует. Оба варианта рабочие; здесь и в скелете главы 7 интерфейс лежит в `repository`.

---

## Внедрение зависимостей (Dependency Injection)

Зависимость - это то, что нужно твоему объекту для работы. `UserService` зависит от репозитория.

Внедрение зависимостей - это передача зависимости снаружи, а не создание внутри:

```go
// Плохо: Service сам создаёт зависимость
func NewUserService() *UserService {
    repo := postgres.NewRepository() // жёсткая привязка к PostgreSQL
    return &UserService{repo: repo}
}

// Хорошо: зависимость передаётся снаружи
func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}
```

В `main.go` ты "собираешь" все зависимости вместе:

```go
repo := postgres.NewUserRepository(db)
svc := service.NewUserService(repo)
handler := handler.NewUserHandler(svc)
```

---

## fx: автоматическое внедрение зависимостей

Когда зависимостей много, ручная сборка в `main.go` становится громоздкой. Библиотека `fx` от Uber автоматизирует это.

```go
app := fx.New(
    fx.Provide(
        postgres.NewUserRepository,
        service.NewUserService,
        handler.NewUserHandler,
    ),
    fx.Invoke(startServer),
)
app.Run()
```

`fx.Provide` говорит: "вот конструкторы". `fx` сам разбирается в каком порядке их вызвать и что куда передать, глядя на типы параметров.

---

## Рабочий пример

```bash
cd example
go run .
```

Посмотри как `main.go` собирает слои вместе, а каждый слой ничего не знает о других через конкретные типы.

---

## Полезные ссылки
- https://www.youtube.com/watch?v=lc3ATNxWQbI
- https://www.youtube.com/watch?v=d4JI_9hWbh8
- https://www.youtube.com/watch?v=B0lV7I3FO4E

## Задания

### Задание 1 - Repository pattern для товаров

Реализуй хранилище товаров в памяти по паттерну Repository:
1. Тип `Product` в domain (ID, Name, Price float64, Stock int)
2. Интерфейс `ProductRepository` с методами `Save`, `FindAll`, `FindByID`, `Delete`
3. Реализацию `InMemoryProductRepository`
4. `ProductService` с методами `Create`, `List`, `Buy` (уменьшает Stock)

Открой [`tasks/task01`](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/06-architecture/6.2-clean-arch/tasks/task01).

### Задание 2 - Подключи fx

Возьми код из задания 1 и перепиши сборку зависимостей в `main.go` с помощью `fx`.

Установи: `go get go.uber.org/fx`

Открой [`tasks/task02`](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/06-architecture/6.2-clean-arch/tasks/task02).
