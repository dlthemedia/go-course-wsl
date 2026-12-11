# Блокировки, SKIP LOCKED, LISTEN/NOTIFY

Продвинутые механики Postgres, которые часто заменяют внешние инструменты (Redis, RabbitMQ, Zookeeper) в простых сценариях координации и очередей.

---

## 1. Уровни блокировок на таблицы

Когда делаешь любой запрос, Postgres автоматически берёт какую-то блокировку на таблицу. Обычно - самую слабую, которая совместима с твоей операцией.

Краткая иерархия (сверху - слабые, снизу - сильные):

| Блокировка | Берёт команда | Конфликтует с |
|------------|---------------|----------------|
| `ACCESS SHARE` | SELECT | только ACCESS EXCLUSIVE |
| `ROW SHARE` | SELECT FOR UPDATE/SHARE | EXCLUSIVE, ACCESS EXCLUSIVE |
| `ROW EXCLUSIVE` | INSERT, UPDATE, DELETE | SHARE и выше |
| `SHARE UPDATE EXCLUSIVE` | VACUUM, ANALYZE, CREATE INDEX CONCURRENTLY | сам с собой |
| `SHARE` | CREATE INDEX (без CONCURRENTLY) | ROW EXCLUSIVE и выше |
| `SHARE ROW EXCLUSIVE` | некоторые `ALTER TABLE` | всё, кроме ACCESS SHARE |
| `EXCLUSIVE` | REFRESH MATERIALIZED VIEW CONCURRENTLY | всё, кроме ACCESS SHARE |
| `ACCESS EXCLUSIVE` | DROP TABLE, TRUNCATE, REFRESH MATERIALIZED VIEW (без CONCURRENTLY), большинство ALTER | **всё, включая SELECT** |

Практические выводы:
- Обычные SELECT и DML не мешают друг другу (разные строки).
- `ALTER TABLE ... ADD COLUMN DEFAULT ...` и сейчас берёт `ACCESS EXCLUSIVE`. Но с PG 11, если дефолт - не `VOLATILE`-функция, таблицу не нужно переписывать, и блокировка держится мгновенно. Для `VOLATILE`-функции (например `now()`) таблицу переписывают - вся таблица стоит.
- `CREATE INDEX` без `CONCURRENTLY` блокирует запись. В проде - всегда `CONCURRENTLY`.
- `REFRESH MATERIALIZED VIEW` без `CONCURRENTLY` блокирует чтение.

---

## 2. Блокировки на строки

`SELECT ... FOR UPDATE/SHARE` - уже обсуждали в [`transactions.md`](./transactions.md). Повторим коротко:

- `FOR UPDATE` - строка "моя до конца транзакции". Другие, пытающиеся `UPDATE/DELETE/SELECT FOR UPDATE` - ждут.
- `FOR NO KEY UPDATE` - как FOR UPDATE, но не блокирует FK на эту строку. Для не-ключевых UPDATE.
- `FOR SHARE` - разделяемая. Другие могут тоже взять FOR SHARE, но не могут UPDATE.
- `FOR KEY SHARE` - самая мягкая, для проверки FK.

---

## 3. SKIP LOCKED - очередь задач на PG

Обычно `SELECT ... FOR UPDATE` на занятой строке **ждёт**. `SKIP LOCKED` - пропускает занятые строки и берёт следующие свободные:

```sql
SELECT id, payload
FROM task_queue
WHERE status = 'pending'
ORDER BY created_at
FOR UPDATE SKIP LOCKED
LIMIT 1;
```

Это превращает таблицу в полноценную очередь с конкурентным потреблением:
- Много воркеров одновременно делают такой SELECT.
- Каждый получает свою задачу, никто не ждёт.
- Voters-коллизии невозможны - Postgres сам гарантирует блокировку.

### Полный скелет воркера

```go
func processOne(ctx context.Context, pool *pgxpool.Pool) error {
    tx, err := pool.Begin(ctx)
    if err != nil { return err }
    defer tx.Rollback(ctx)

    var id int64
    var payload []byte
    err = tx.QueryRow(ctx, `
        SELECT id, payload FROM task_queue
        WHERE status = 'pending'
        ORDER BY created_at
        FOR UPDATE SKIP LOCKED
        LIMIT 1
    `).Scan(&id, &payload)
    if errors.Is(err, pgx.ErrNoRows) {
        return ErrNoTasks
    }
    if err != nil { return err }

    // ... обработка payload

    _, err = tx.Exec(ctx,
        `UPDATE task_queue SET status = 'done', processed_at = now() WHERE id = $1`,
        id)
    if err != nil { return err }

    return tx.Commit(ctx)
}
```

### Плюсы vs внешняя очередь (RabbitMQ/Kafka)

- **Одна инфраструктура.** Не нужен отдельный сервис.
- **Атомарность.** Задача и её бизнес-изменения - в одной транзакции. Если UPDATE упал - статус не сменился, задача вернётся.
- **SQL-видимость.** Можно смотреть и править глазами: `SELECT * FROM task_queue WHERE ...`.
- **Миграции состояния.** Просто миграция схемы, не танцы с message-брокером.

### Минусы

- **Нагрузка.** 10k воркеров, опрашивающих БД раз в секунду - 10k RPS только на очередь.
- **Нет кросс-сервисной маршрутизации.** Это не pub/sub, это именно очередь задач.
- **Polling latency.** Воркеры опрашивают - минимум 50-500 мс задержки. Для realtime не подходит.

Хорошо для: бэкграунд-задач, email-рассылок, outbox-паттерна (транзакционная публикация событий).

Плохо для: потоковых событий (миллионы в секунду), pub/sub, cross-service messaging.

---

## 4. Advisory locks - application-level блокировки

Обычные блокировки Postgres привязаны к строкам/таблицам. Advisory lock - **произвольная** блокировка по числовому ID. Что она "защищает" - решает приложение.

```sql
SELECT pg_advisory_lock(42);    -- берём блокировку 42 (ждём, если занята)
SELECT pg_try_advisory_lock(42); -- попытка без ожидания, возвращает bool
SELECT pg_advisory_unlock(42);
```

Есть версии:
- `pg_advisory_xact_lock(...)` - держится до конца транзакции, освобождается автоматически на COMMIT/ROLLBACK.
- `pg_advisory_lock(...)` - держится до явного unlock или до конца соединения.

Двухключевая форма: `pg_advisory_lock(int, int)` - чтобы было больше пространства имён и не пересекаться случайно.

### Типовые применения

**1. Singleton job.** Несколько подов сервиса, один из них должен делать cron-таску:
```go
acquired, _ := pool.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, 12345).Scan(...)
if !acquired {
    return // кто-то другой уже делает
}
defer pool.Exec(ctx, `SELECT pg_advisory_unlock($1)`, 12345)
doTheJob()
```

**2. Мьютекс по бизнес-ключу.** Обработка заказа ID = X параллельно двумя воркерами опасна:
```go
pool.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, orderID)
// всё в этой транзакции знает, что orderID - "наш"
```

**3. Миграции.** `goose`, `migrate` берут advisory lock перед применением миграций - чтобы два процесса не ломали схему одновременно.

### Нюансы

- Advisory lock **не связан с данными**. Кто не зовёт `pg_advisory_lock`, тот просто работает с таблицей как обычно.
- Если соединение оборвалось - не-xact advisory lock освобождается. Но если приложение "подвисло" - удерживается.
- Два разных смысла блокировки с одним и тем же числом = коллизия. Поэтому двухключевая форма (namespace + ID) безопаснее.

---

## 5. LISTEN / NOTIFY - pub/sub встроенный

Postgres умеет рассылать сообщения между соединениями:

```sql
-- в одном соединении
LISTEN user_events;

-- в другом
NOTIFY user_events, 'user_42_updated';
-- или
SELECT pg_notify('user_events', 'user_42_updated');
```

Все слушатели канала получают сообщение в момент COMMIT транзакции, в которой сделан NOTIFY.

### В Go через pgx

```go
conn, _ := pool.Acquire(ctx)
defer conn.Release()

_, err := conn.Exec(ctx, "LISTEN user_events")
if err != nil { return err }

for {
    n, err := conn.Conn().WaitForNotification(ctx)
    if err != nil { return err }
    fmt.Println("channel:", n.Channel, "payload:", n.Payload)
}
```

`WaitForNotification` блокирующий - горутина висит на этом соединении.

### Типовые применения

- **Инвалидация кеша.** Изменил запись - NOTIFY в канал "cache:users". Все инстансы сервиса получили и сбросили свой кеш по user_id.
- **Реактивные обновления.** Триггер на таблице делает NOTIFY - внешний сервис получает и делает что-то.
- **Real-time dashboards.** Изменение в БД > NOTIFY > WebSocket в браузер.

### Ограничения

- **Payload до 8000 байт** (жёсткий предел: более длинный сервер отклоняет с ошибкой `payload string too long`).
- **Нет персистентности.** Если слушатель отвалился - пропустил сообщения.
- **Bound to connection.** Если соединение в пуле возвращается - подписка теряется. Нужен dedicated connection.
- **Не масштабируется на миллионы сообщений** - это не Kafka.

Идеально для десятков/сотен сообщений в секунду с допустимой потерей. Для надёжного pub/sub - отдельный broker.

---

## 6. Outbox-паттерн через PG

Классическая задача: "атомарно записать в БД и отправить событие в Kafka/RabbitMQ". Прямой подход ломается: если после commit'а БД упадёт publish в Kafka - событие потеряно. Если сначала publish, потом commit БД - наоборот.

Outbox:
1. В той же транзакции, где пишешь бизнес-данные, пишешь строку в таблицу `outbox(event_type, payload, created_at)`.
2. Отдельный воркер читает outbox через `SELECT ... FOR UPDATE SKIP LOCKED`, шлёт в брокер, удаляет/помечает.

Плюсы:
- Атомарность: данные и событие либо оба есть, либо оба нет.
- Переживаемость: воркер упал - события остались в outbox.
- At-least-once: событие может быть отправлено дважды (при падении воркера после publish, но до удаления). Consumer должен быть идемпотентен.

Это стандартный паттерн для микросервисов. Хорошо работает поверх описанной выше очереди на PG.

---

## 7. Частые ошибки

1. **`pg_advisory_lock` без `xact`.** Соединение возвращается в пул, lock остаётся - следующий пользователь не может понять, что происходит.
2. **`LISTEN` через пул без pin'нинга соединения.** Подписка живёт на конкретном соединении, если оно возвращается в пул - сообщения идут мимо.
3. **Очередь на PG с polling раз в 10 мс.** Под нагрузкой БД встаёт от холостых SELECT'ов. Либо увеличь интервал, либо добавь `LISTEN/NOTIFY` для wake-up.
4. **`FOR UPDATE` без `SKIP LOCKED` в очереди.** Воркеры начинают ждать друг друга. Пропускная способность = 1.
5. **Огромный `ALTER TABLE` на hot таблице.** Блокировка `ACCESS EXCLUSIVE` положила сервис - проверяй заранее, что именно делает каждая команда ALTER.
6. **Выстрел в колено через `LOCK TABLE`.** Почти никогда не нужно. Задумайся, что именно ты защищаешь.

---

## 8. Проверь себя

1. В чём разница между `FOR UPDATE` и `FOR SHARE`?
2. Что такое `SKIP LOCKED` и какую задачу она решает?
3. Приведи пример, где SKIP LOCKED заменяет внешний message broker.
4. Что такое advisory lock и чем он отличается от обычного?
5. Когда нужен `pg_advisory_xact_lock` vs `pg_advisory_lock`?
6. Как `LISTEN/NOTIFY` использует pgx для pub/sub?
7. Какие ограничения у NOTIFY (размер, персистентность)?
8. Что такое outbox и какую проблему распределённых систем он решает?
9. Почему `ALTER TABLE ADD COLUMN DEFAULT ...` раньше переписывал всю таблицу, а с PG 11 - не всегда?
10. Когда `CREATE INDEX` стоит делать `CONCURRENTLY`?

---

## Практика

В `go-course-tasks-postgres`:

- [`05-advanced/task01`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/05-advanced/task01) - LISTEN/NOTIFY с реактивным обновлением кеша.
- [`05-advanced/task02`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/05-advanced/task02) - Advisory locks для координации воркеров.
- [`05-advanced/task03`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/05-advanced/task03) - SKIP LOCKED как очередь задач.

Дальше - [`monitoring.md`](./monitoring.md): как понимать, что происходит внутри БД.
