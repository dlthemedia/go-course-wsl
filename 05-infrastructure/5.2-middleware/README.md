# 5.2. Middleware: цепочки обработчиков, логирование, аутентификация (JWT/Paseto)

## 1. Концепция

В HTTP-сервисе есть сквозные задачи: логирование, аутентификация, трассировка, ограничения по времени.  
Если писать их в каждом handler вручную, код быстро становится шумным и хрупким.

Middleware решает эту проблему:
- выделяет общую инфраструктурную логику в переиспользуемые блоки;
- формирует единый pipeline обработки запроса;
- сохраняет чистоту бизнес-обработчиков.

Ключевая цель раздела: научиться строить управляемую цепочку middleware и подключать туда безопасность (JWT/Paseto) без связки с конкретной бизнес-логикой.

## 2. Теория

### 2.1 Что такое middleware в `net/http`

Классическая сигнатура:

```go
type Middleware func(http.Handler) http.Handler
```

Middleware принимает "следующий" обработчик и возвращает новый обработчик с дополнительным поведением.

### 2.2 Порядок middleware имеет значение

В цепочке порядок влияет на результат:
- внешний middleware выполняется раньше на входе;
- и позже на выходе (эффект "матрешки").

Пример типового порядка:
1. request-id;
2. логирование;
3. таймаут/лимиты;
4. аутентификация;
5. бизнес-обработчик.

### 2.3 Логирование на уровне middleware

Логирование в middleware дает единый формат событий:
- метод, путь, статус, длительность;
- request-id, user-id (если известен);
- ошибки с контекстом.

Для Go 1.21+ стандартно использовать `log/slog`.

### 2.4 Аутентификация через middleware

Идея проста:
- middleware читает `Authorization: Bearer <token>`;
- валидирует токен (JWT или Paseto);
- кладет claims в `context.Context`;
- пропускает запрос дальше или возвращает `401`.

Важно: middleware не должен знать бизнес-правила домена. Его задача - установить identity/claims, а не принимать продуктовые решения.

### 2.5 JWT и Paseto: практический взгляд

- JWT широко распространен, много экосистемных библиотек.
- Paseto делает безопасные конфигурации более "по умолчанию".

На уровне архитектуры сервиса стоит абстрагироваться интерфейсом верификатора токена. Тогда смена формата токена не ломает весь слой HTTP.

## 3. Примеры

Полный пример middleware-цепочки с логированием и аутентификацией - см. [example/main.go](example/main.go).

## 4. Частые ошибки и нюансы

1. Неверный порядок middleware  
   Например, auth до request-id/логирования усложняет анализ отказов.

2. Слишком "толстый" middleware  
   Если middleware начинает принимать продуктовые решения, нарушается разделение ответственности.

3. Жесткая привязка к библиотеке токенов  
   Прямая зависимость handler'ов от конкретного JWT/Paseto-пакета усложняет миграцию.

4. Логирование без контекста  
   Лог "request failed" без метода, пути, статуса и длительности почти бесполезен.

5. Небезопасная работа с `context.WithValue`  
   Строковые ключи и отсутствие type assertion-проверок приводят к конфликтам и паникам.

6. Возврат `500` вместо `401` при проблеме с токеном  
   Ошибка авторизации - это не внутренняя ошибка сервера.

## 5. Практика

### Задание 1. Chain helper

Реализуй `type Middleware func(http.Handler) http.Handler` и функцию `Chain`.

Проверь порядок исполнения на двух простых middleware, которые пишут логи "before/after".

📂 Задание: [tasks/task01/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task01)  

### Задание 2. Logging middleware

Сделай `LoggingMiddleware` на `slog`, который пишет: метод, путь, статус, длительность.

Подключи middleware к `GET /health` и проверь вывод.

📂 Задание: [tasks/task02/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task02)  

### Задание 3. Bearer token parser

Реализуй функцию `extractBearerToken(header string) (string, error)`:
- пустой header > `ErrEmptyHeader`
- нет префикса `Bearer ` > `ErrInvalidFormat`
- токен пустой > `ErrEmptyToken`

📂 Задание: [tasks/task03/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task03)  

### Задание 4. Auth middleware

Реализуй `AuthMiddleware(verifier TokenVerifier) func(http.Handler) http.Handler`.

Middleware читает `Authorization: Bearer <token>`, верифицирует через `TokenVerifier`, кладёт `Claims` в `context`, при ошибке возвращает `401`.

📂 Задание: [tasks/task04/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task04)  

### Задание 5. JWT/Paseto адаптеры

Реализуй две mock-реализации `TokenVerifier`: `JWTVerifier` и `PasetoVerifier`.

Цель: убедиться, что HTTP-слой не знает о конкретном формате токена.

📂 Задание: [tasks/task05/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task05)  

### Задание 6. Интеграция: публичный и защищённый endpoint

Собери сервер с двумя маршрутами:
- `GET /health` - публичный, только `LoggingMiddleware`
- `GET /api/v1/me` - `Chain(LoggingMiddleware, AuthMiddleware)`

📂 Задание: [tasks/task06/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task06)  

### Задание 7. Recovery middleware

Реализуй `RecoveryMiddleware(logger *slog.Logger) Middleware`:
- перехватывает паники через `defer + recover()`
- логирует panic-значение (уровень `Error`)
- возвращает клиенту `500 Internal Server Error`

📂 Задание: [tasks/task07/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task07)  

### Задание 8. Rate limiting middleware

Реализуй `RateLimitMiddleware(maxRequests int, window time.Duration) Middleware`:
- ограничивает число запросов с одного IP по алгоритму fixed window
- при превышении возвращает `429 Too Many Requests`
- используй `map[string]*rateBucket` + `sync.Mutex`

📂 Задание: [tasks/task08/](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.2-middleware/tasks/task08)  
