# Транзакции в PostgreSQL

Транзакция - это способ сказать базе: "вот этот набор изменений применяй как одно целое". Если что-то пошло не так - ничего не применяй.

На собесах это самый частый вопрос по БД, потому что за ним стоит понимание, как база защищает данные под конкурентной нагрузкой.

---

## 1. Зачем нужна транзакция

Классический пример - перевод денег с одного счёта на другой:

```sql
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
```

Если между этими двумя UPDATE упадёт сервер, приложение или пропадёт сеть - 100 рублей исчезнут. Транзакция гарантирует, что оба UPDATE либо произойдут вместе, либо не произойдут вообще:

```sql
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
COMMIT;
```

При ошибке - `ROLLBACK` откатывает всё сделанное внутри `BEGIN ... COMMIT`.

---

## 2. ACID - четыре свойства транзакции

- **A**tomicity - всё или ничего. Либо вся транзакция применилась, либо ни одного изменения.
- **C**onsistency - после транзакции БД остаётся в консистентном состоянии (внешние ключи, CHECK, NOT NULL). Это свойство про инварианты схемы, а не про конкурентность.
- **I**solation - параллельные транзакции не "видят грязи" друг друга. Степень изоляции настраивается (см. [`isolation.md`](./isolation.md)).
- **D**urability - после `COMMIT` данные гарантированно сохранены даже при падении сервера. Для этого нужен WAL (см. [`storage-internals.md`](./storage-internals.md)).

Постгрес даёт все четыре. Некоторые NoSQL-базы жертвуют частью ради скорости или распределённости.

---

## 3. Транзакция из Go с `pgx`

```go
func transfer(ctx context.Context, pool *pgxpool.Pool, fromID, toID int64, amount int64) error {
    tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
    if err != nil {
        return fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback(ctx) // безопасно: после Commit Rollback - no-op

    var balance int64
    err = tx.QueryRow(ctx,
        `SELECT balance FROM accounts WHERE id = $1 FOR UPDATE`, fromID,
    ).Scan(&balance)
    if err != nil {
        return fmt.Errorf("lock from account: %w", err)
    }
    if balance < amount {
        return ErrInsufficientFunds
    }

    _, err = tx.Exec(ctx,
        `UPDATE accounts SET balance = balance - $1 WHERE id = $2`, amount, fromID)
    if err != nil {
        return fmt.Errorf("debit: %w", err)
    }
    _, err = tx.Exec(ctx,
        `UPDATE accounts SET balance = balance + $1 WHERE id = $2`, amount, toID)
    if err != nil {
        return fmt.Errorf("credit: %w", err)
    }

    return tx.Commit(ctx)
}
```

Ключевые моменты:
- **`defer tx.Rollback(ctx)`** всегда сразу после `Begin`. Если `Commit` прошёл - `Rollback` безопасно вернёт ошибку "уже закрыта", и ты её игнорируешь. Если вылетели с ошибкой посередине - откат случится сам.
- **`SELECT ... FOR UPDATE`** - строка блокируется до конца транзакции. Другая транзакция, которая попытается её тронуть, будет ждать.
- **`context.Context`** обязателен. Без дедлайна транзакция может висеть бесконечно, удерживая блокировки и снимая снапшот MVCC.

---

## 4. SAVEPOINT - "вложенные транзакции"

Настоящих вложенных транзакций в PostgreSQL нет. Но есть `SAVEPOINT` - точка, к которой можно откатить часть работы, оставив транзакцию живой:

```sql
BEGIN;
INSERT INTO orders(...) VALUES (...);

SAVEPOINT before_items;
INSERT INTO order_items(...) VALUES (...);
-- ошибка: продукт больше не в наличии
ROLLBACK TO SAVEPOINT before_items;
-- заказ остался, товарные позиции откатились

INSERT INTO order_items(...) VALUES (...);  -- другой товар
COMMIT;
```

В Go `pgx` даёт `tx.Begin(ctx)` внутри транзакции - это именно savepoint под капотом. Удобно для retry маленького куска без перезапуска всей транзакции.

Типовое применение:
- Попытка добавить запись с уникальным ключом - если конфликт, откатиться и попробовать иначе.
- Обработать один "строчный" баг в пакетной операции, не отменяя всю партию.

---

## 5. Deadlock - как появляется и что делать

Deadlock возникает, когда две транзакции ждут блокировок друг друга:

```
T1: UPDATE accounts WHERE id = 1;  -- лочит 1
T2: UPDATE accounts WHERE id = 2;  -- лочит 2
T1: UPDATE accounts WHERE id = 2;  -- ждёт 2
T2: UPDATE accounts WHERE id = 1;  -- ждёт 1
-- круг, никто не двинется
```

PostgreSQL детектит такое состояние (раз в секунду сканирует граф ожидания) и **рубит одну из транзакций**:

```
ERROR:  deadlock detected
DETAIL: Process 12345 waits for ShareLock on transaction 67890; ...
SQLSTATE: 40P01
```

### Как избежать

1. **Единый порядок блокировок.** Всегда `ORDER BY id` перед обновлением множества строк:
   ```sql
   SELECT * FROM accounts WHERE id = ANY($1) ORDER BY id FOR UPDATE;
   ```
   Если все транзакции берут блокировки в одном и том же порядке - цикла быть не может.

2. **Короткие транзакции.** Чем меньше строк лочишь и чем быстрее коммитишь - тем реже попадаешь в deadlock.

3. **Retry на уровне приложения.** Deadlock - штатная ситуация. Обработчик:
   ```go
   var pgErr *pgconn.PgError
   if errors.As(err, &pgErr) && pgErr.Code == "40P01" {
       // повторить транзакцию
   }
   ```

Ошибку `serialization_failure` (`40001`) - это не deadlock, а отказ транзакции на уровне SERIALIZABLE - тоже обычно ретрают. См. дальше.

---

## 6. Retry на serialization_failure

При `SERIALIZABLE` или `REPEATABLE READ` Postgres может вернуть ошибку сериализации: две транзакции выполнились в параллели, и движок решил, что результат нельзя получить никаким последовательным порядком. Это штатное поведение - транзакцию надо просто перезапустить.

Идиоматичный ретрай:

```go
func retry(ctx context.Context, fn func(context.Context) error) error {
    const maxAttempts = 5
    for attempt := 1; attempt <= maxAttempts; attempt++ {
        err := fn(ctx)
        if err == nil {
            return nil
        }
        var pgErr *pgconn.PgError
        if !errors.As(err, &pgErr) {
            return err
        }
        switch pgErr.Code {
        case "40001", "40P01": // serialization_failure, deadlock_detected
            backoff := time.Duration(1<<attempt) * 10 * time.Millisecond
            select {
            case <-time.After(backoff):
            case <-ctx.Done():
                return ctx.Err()
            }
            continue
        default:
            return err
        }
    }
    return fmt.Errorf("max retries exceeded")
}
```

Требование: **транзакция должна быть идемпотентна** - повтор не должен ломать данные. Обычно это так, потому что retry перезапускает всю `fn` с нуля, включая чтение состояния.

Антипаттерн: ретраить без экспоненциальной задержки и без лимита попыток - при проблеме с БД сервис сам себя завалит.

---

## 7. Долгие транзакции - чем опасны

Если транзакция висит открытой 10 минут - всем плохо. Причины:

1. **Блокировки не отдаются.** Строки, которые ты захватил через `FOR UPDATE` или поменял, недоступны другим.
2. **Снапшот MVCC удерживается.** Старые версии строк (от других транзакций) не могут быть почищены VACUUM, пока "кто-то их возможно ещё читает". Таблицы пухнут.
3. **`idle in transaction`.** В `pg_stat_activity` такое соединение светится этим статусом и приводит DBA в ужас.

Защита:
- `context.WithTimeout` в Go - выставляй дедлайн на транзакцию (обычно секунды, не минуты).
- Server-side `idle_in_transaction_session_timeout` - Postgres сам убьёт соединение через N секунд бездействия внутри транзакции.
- Не начинай транзакцию до того, как собрал все данные от пользователя/внешних систем. "Открою транзакцию и подожду ответ от внешнего API" - худшее, что можно сделать.

---

## 8. Автокоммит vs явная транзакция

Если не открывать `BEGIN`, каждый отдельный SQL выполняется в своей неявной транзакции и коммитится сразу (autocommit). Это ок для одиночных запросов.

Но если у тебя два `UPDATE` без `BEGIN` - они **не атомарны**. Между ними может упасть сеть, и первый останется применённым, второй - нет.

В Go `pgxpool.Pool.Exec(ctx, ...)` - это autocommit. Транзакция нужна через `pool.BeginTx(ctx, opts)`.

---

## 9. Частые ошибки

1. **Забыт `Rollback`/`Commit`.** Соединение возвращается в пул "грязным", следующий пользователь может унаследовать открытую транзакцию.
2. **Чтение вне транзакции, запись в транзакции.** Если логика "прочитать > проверить > записать", а чтение идёт мимо `tx` - данные могли измениться между этими шагами.
3. **Огромные транзакции.** Ночная пересборка из десятков тысяч INSERT в одной транзакции - ок для atomicity, плохо для WAL и репликации.
4. **Блокировки в бизнес-пике.** `LOCK TABLE ... IN EXCLUSIVE MODE` в середине рабочего дня на миллионной таблице - путь к деградации.
5. **Retry любых ошибок.** Ретраят **только** транзакции с `40001` / `40P01`. Уникальные ключи, CHECK, внешние ключи - это бизнес-ошибки, их не ретраят.
6. **Transaction per HTTP request через middleware.** Соблазнительно, но на самом деле делает ручку, которая не ходит в БД, тоже "платной" из-за BEGIN/COMMIT. Открывай транзакции там, где они реально нужны.

---

## 10. Проверь себя

1. Чем `BEGIN ... COMMIT` отличается от отдельных запросов в autocommit?
2. Зачем нужен `SAVEPOINT`? Это "настоящая вложенная транзакция"?
3. Как PostgreSQL ловит deadlock и что делает? Какой SQLSTATE возвращает?
4. Что должно быть истинным для транзакции, чтобы её можно было безопасно ретраить?
5. Почему "открою транзакцию, схожу во внешнее API, закрою" - плохая идея?
6. Что такое `idle in transaction` и почему DBA его не любят?
7. Какие SQLSTATE-коды уместно ретраить, а какие - нет?
8. Как сделать детерминированный порядок блокировок в транзакции, обновляющей несколько строк?
9. Зачем `FOR UPDATE` в `SELECT`, если дальше будет `UPDATE`?
10. Что случится, если процесс упадёт после `UPDATE`, но до `COMMIT`?

---

## Практика

В `go-course-tasks-postgres`:

- [`02-transactions/task01`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/02-transactions/task01) - Перевод денег, правильная атомарность.
- [`02-transactions/task02`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/02-transactions/task02) - Savepoints.
- [`02-transactions/task03`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/02-transactions/task03) - Retry при `40001`.

Дальше - [`isolation.md`](./isolation.md), где разберём, от чего именно защищают уровни изоляции.
