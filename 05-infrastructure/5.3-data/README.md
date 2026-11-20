# 5.3. Работа с данными: PostgreSQL + `pgx`, `sqlc` (или Ent)

> Этот раздел - большой. Ниже короткое введение про стек и пул соединений, а дальше - отдельные файлы-курсы по темам, которые чаще всего всплывают на собесе и в проде.

## Карта раздела

| Файл | О чём |
|------|-------|
| [`transactions.md`](./transactions.md) | Транзакции, SAVEPOINT, deadlock, retry на serialization failure |
| [`isolation.md`](./isolation.md) | MVCC, Read Committed / Repeatable Read / Serializable, аномалии, write skew |
| [`indexes-and-planning.md`](./indexes-and-planning.md) | B-tree / GIN / GiST / BRIN, partial, EXPLAIN, ORDER BY, когда индекс не помогает |
| [`storage-internals.md`](./storage-internals.md) | Как физически хранятся строки, ctid / xmin / xmax, TOAST, WAL, TXID wraparound |
| [`data-types.md`](./data-types.md) | text vs varchar, JSON/JSONB, массивы, даты, enum, range, uuid |
| [`bulk-io.md`](./bulk-io.md) | COPY, batch, почему 100k INSERT - плохо, триггеры, sequences |
| [`partitions-and-views.md`](./partitions-and-views.md) | Партиционирование, materialized view, CTE, window functions |
| [`locks-and-async.md`](./locks-and-async.md) | Advisory locks, SKIP LOCKED, LISTEN/NOTIFY, outbox |
| [`monitoring.md`](./monitoring.md) | pg_stat_activity, pg_stat_statements, размеры таблиц, pg_terminate_backend |

Практика - отдельный репозиторий [**go-course-tasks-postgres**](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres): 14 задач по транзакциям, изоляции, индексам и продвинутым фичам.

---

## 1. Концепция

На инфраструктурном уровне сервис почти всегда упирается в хранилище.  
Наша цель - сделать доступ к данным:
- предсказуемым по производительности;
- безопасным по типам;
- удобным для сопровождения.

Практический стек для Go:
- PostgreSQL как основная реляционная БД;
- `pgx` как производительный драйвер/клиент;
- `sqlc` как генератор type-safe кода по SQL (альтернатива: Ent).

Главная идея раздела: SQL остается явным и контролируемым, но ручной `Scan` и рутинные ошибки типизации минимизируются.

## 2. Теория

### 2.1 Почему `pgx`, а не только `database/sql`

`pgx` дает:
- хороший контроль над пулом соединений (`pgxpool`);
- нативную работу с PostgreSQL-типами;
- удобные API для транзакций и batch-операций.

Во многих production-проектах `pgx` используется как стандартный путь к Postgres.

### 2.2 Пул соединений и `context.Context`

Подход по умолчанию:
- создаем один `*pgxpool.Pool` на процесс;
- прокидываем `context.Context` в каждый запрос;
- закрываем пул при shutdown приложения.

Почему это важно:
- без пула сервис быстро упрется в latency и лимиты соединений;
- без context сложно управлять таймаутами и отменой запросов.

### 2.3 SQL как источник истины + `sqlc`

`sqlc` берет SQL-файлы и генерирует Go-код:
- структуры параметров и результатов;
- методы `GetByID`, `Create`, `List` и т.д.;
- compile-time проверку типов на стороне Go.

Итог: вы пишете нормальный SQL, но вызываете его как обычные типизированные функции.

### 2.4 Где Ent уместен

Ent полезен, если:
- нужен DSL для схемы и связей;
- команда предпочитает модель "сначала Go-тип, потом SQL";
- важны хуки/граф-запросы из коробки.

Но в курсе для инфраструктурной прозрачности делаем основной акцент на `pgx + sqlc`.

### 2.5 Транзакции и границы консистентности

Транзакция нужна, когда несколько шагов должны выполниться атомарно.  
Правило: "все прошло" или "все откатилось".

Базовый паттерн:
1. `Begin`;
2. набор SQL-команд;
3. `Commit` при успехе, `Rollback` при ошибке.

### 2.6 Миграции и версия схемы

Схема БД должна жить в миграциях (например, `goose`, `migrate`).  
Нельзя полагаться на "ручные изменения в проде" - это ломает воспроизводимость окружений.

### 2.7 Настройка пула соединений

У `database/sql` и `pgxpool` есть несколько ручек, без которых пул работает "как получится":

```go
db.SetMaxOpenConns(25)                  // максимум одновременно открытых
db.SetMaxIdleConns(25)                  // сколько держать свободными
db.SetConnMaxIdleTime(5 * time.Minute)  // закрывать после простоя
db.SetConnMaxLifetime(30 * time.Minute) // ротация (важно для балансировщиков и reset-ов)
```

`pgxpool.Config` выглядит иначе, но логика та же: `MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime`, `HealthCheckPeriod`.

Ориентиры:
- **`MaxOpenConns`**: обычно `количество воркеров приложения × 1-2`. Больше, чем разрешает БД (`max_connections`), выставлять бессмысленно.
- **`MaxIdleConns == MaxOpenConns`**: иначе пул будет закрывать и открывать соединения под нагрузкой, теряя производительность.
- **`ConnMaxLifetime`**: 15-30 минут. Нужно, чтобы соединения обновлялись (DNS, балансировщики типа pgbouncer, обновления сертификатов).

Симптом неправильной настройки - `p99` резко скачет, профиль показывает ожидание в `(*DB).Conn`.

### 2.8 Prepared statements и batch

**Prepared statements** позволяют сервер-сайд закешировать план выполнения и передавать только параметры. В `pgx` они создаются автоматически при повторном использовании одного запроса - специально готовить не надо.

Важно: если перед БД стоит **PgBouncer в transaction mode** - prepared statements ломаются (план теряется между транзакциями). Лечится либо переходом на session mode, либо отключением кэша prepared в pgx.

**Batch** нужен, когда надо отправить много однотипных запросов в одном round-trip:

```go
batch := &pgx.Batch{}
for _, u := range users {
    batch.Queue("INSERT INTO users(id, name) VALUES ($1, $2)", u.ID, u.Name)
}
br := pool.SendBatch(ctx, batch)
defer br.Close()
for range users {
    if _, err := br.Exec(); err != nil { return err }
}
```

Для массовой загрузки `COPY` быстрее любых INSERT-ов: `pool.CopyFrom(ctx, ...)`.

### 2.9 Типичные анти-паттерны запросов

**N+1 queries.** Получаем список пользователей, потом для каждого - его заказы отдельным запросом. Решение: один `JOIN` или `WHERE id = ANY($1)` со слайсом id.

**Необработанный `rows.Err()`.** После цикла `for rows.Next()` нужно проверять `rows.Err()` - там могут быть сетевые ошибки, возникшие после первого успешного Scan.

**`defer rows.Close()` забыт.** Незакрытый `Rows` удерживает соединение в пуле до таймаута. Всегда `defer rows.Close()` сразу после получения.

**Транзакция без таймаута.** Долгая транзакция держит блокировки и снапшоты (pg_stat_activity "idle in transaction"). Передавай `ctx` с дедлайном в `BeginTx`.

**Retry без ограничения.** Сетевые ошибки или `serialization_failure` надо ретраить, но с экспоненциальной задержкой и лимитом попыток. Иначе при падении БД сервис ложится под собственной нагрузкой.

## 3. Примеры

См. [example/main.go](example/main.go) - паттерн Repository с in-memory реализацией.

Пример демонстрирует:
- определение доменной модели (`User`) и sentinel-ошибки (`ErrUserNotFound`);
- интерфейс `UserRepository` с методами `Create`, `GetByID`, `List`;
- реализацию `InMemoryUserRepository` (в production заменяется на `pgx`/`sqlc`);
- использование `context.Context` во всех методах.

## 4. Частые ошибки и нюансы

1. Новый коннект на каждый запрос  
   Без пула сервис теряет производительность и быстро исчерпывает лимит подключений.

2. Отсутствие context-таймаутов на SQL  
   Подвисший запрос блокирует воркеры и деградирует весь API.

3. SQL-ошибки "просачиваются" наружу как есть  
   Лучше преобразовывать их в понятные доменные/транспортные ошибки.

4. Смешивание транзакционного и нетранзакционного доступа  
   Если часть операций идет мимо `tx`, атомарность нарушается.

5. Хранение миграций "в голове команды"  
   Только versioned-миграции дают воспроизводимый деплой.

6. Слепая вера в ORM/генератор  
   `sqlc` и Ent не отменяют понимание SQL, индексов и планов выполнения.

## 5. Практика

### Задача 1. AccountRepository ([tasks/task01](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.3-data/tasks/task01))

Реализуй интерфейс `AccountRepository` с методами `Create` и `GetByID`.  
Хранение - in-memory `map`. Ошибка "не найден" - sentinel `ErrAccountNotFound`.


### Задача 2. Transfer Service ([tasks/task02](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/05-infrastructure/5.3-data/tasks/task02))

Добавь сервисный слой с методом `Transfer(fromID, toID, amount)`.  
Обработай ошибки: аккаунт не найден, недостаточно средств.


---

## Уровни изоляции PostgreSQL: визуально

| Аномалия | Read Committed | Repeatable Read | Serializable |
|---|---|---|---|
| Dirty Read | ✅ нет | ✅ нет | ✅ нет |
| Non-repeatable | ❌ возможна | ✅ нет | ✅ нет |
| Phantom Read | ❌ возможна | ⚠️ частично | ✅ нет |
| Write Skew | ❌ возможна | ❌ возможна | ✅ нет |

> По умолчанию в PG: **READ COMMITTED**

```
BEGIN;
SET TRANSACTION ISOLATION LEVEL REPEATABLE READ;
-- теперь повторное SELECT вернёт те же строки
-- даже если другая транзакция их изменила
COMMIT;
```

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **Пул соединений.** Зачем в `database/sql` выставлять `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`? Что пойдёт не так, если оставить значения по умолчанию?
2. **`MaxIdleConns` != `MaxOpenConns`.** Почему держать `MaxIdleConns` меньше, чем `MaxOpenConns`, часто плохая идея?
3. **`ConnMaxLifetime`.** Зачем вообще закрывать живое рабочее соединение? Приведи два сценария, где это спасает.
4. **Сколько коннектов ставить.** От чего зависит правильное `MaxOpenConns`? Почему "побольше - получше" не работает?
5. **`pgx` vs `database/sql`.** Что даёт `pgx`, чего не даёт стандартный `database/sql`? Когда всё-таки разумно оставить `database/sql`?
6. **Prepared statements.** Что они дают? Почему с PgBouncer в transaction mode они могут ломаться? Как это чинят?
7. **Batch vs COPY.** Когда выбрать `pgx.Batch`, а когда `CopyFrom`? Какой предел у каждого подхода по объёму?
8. **N+1 queries.** По каким симптомам видно N+1 в логах/метриках? Как его переписать через `ANY($1)` или `JOIN`?
9. **`rows.Close`.** Что произойдёт с пулом, если забыть `defer rows.Close()` в горячем эндпоинте под нагрузкой?
10. **`rows.Err()` после цикла.** Что может вернуть `rows.Err()`, если `for rows.Next()` уже отработал успешно?
11. **Транзакции и context.** Почему `tx, _ := db.BeginTx(ctx, nil)` без дедлайна в `ctx` - потенциальная мина? Что такое "idle in transaction" и почему DBA его ненавидят?
12. **Уровни изоляции.** Какая аномалия возможна в Read Committed, но не в Repeatable Read? Что такое write skew и почему от него не защищает RR, но защищает Serializable?
13. **Retry.** Какие ошибки SQL-уровня имеет смысл ретраить (sqlstate), какие - нет? Почему retry без ограничения опасен?
14. **Миграции.** Почему схема должна жить в версионируемых миграциях, а не создаваться "при старте приложения"? Как безопасно добавить колонку под нагрузкой без `ALTER TABLE` с блокировкой?
15. **`sqlc` vs Ent vs ORM.** Что `sqlc` даёт по сравнению с ORM? Какой главный компромисс?

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-postgres](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres)** - задачи по PostgreSQL:

```
Что внутри:
• Транзакции и уровни изоляции
• Оптимистичная блокировка (SELECT ... FOR UPDATE)
• Индексы: B-tree, GIN, partial
• Миграции через goose/migrate
• EXPLAIN ANALYZE: читаем планы запросов
• Типы PostgreSQL в pgx
```
