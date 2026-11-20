# Партиции, materialized views, CTE

Три темы, которые помогают жить с большими данными и сложными запросами.

---

## 1. Зачем нужны партиции

Таблица выросла до десятков-сотен гигабайт. Симптомы:
- `VACUUM` идёт часами.
- Индексы по времени создания огромные, перестают помещаться в кеш.
- Удаление старых данных через `DELETE WHERE created_at < ...` блокирует всё на часы.

Партиционирование - разбиение логически одной таблицы на несколько физических, по ключу. Planner автоматически отфильтровывает ненужные партиции (**partition pruning**).

### Типы

- **RANGE** - по диапазону. Типично для дат: одна партиция на месяц/день.
- **LIST** - по списку значений. Например, по региону/стране.
- **HASH** - равномерное распределение по хешу ключа. Когда нет "естественного" деления, но хочется шардирования.

### Пример

```sql
CREATE TABLE events (
    id bigint GENERATED ALWAYS AS IDENTITY,
    user_id bigint NOT NULL,
    event_ts timestamptz NOT NULL,
    payload jsonb,
    PRIMARY KEY (id, event_ts)   -- ключ обязан включать partition key
) PARTITION BY RANGE (event_ts);

CREATE TABLE events_2024_01 PARTITION OF events
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
CREATE TABLE events_2024_02 PARTITION OF events
    FOR VALUES FROM ('2024-02-01') TO ('2024-03-01');
-- ...
```

Дальше работаем с `events` как с обычной таблицей. INSERT попадёт в нужную партицию автоматически, SELECT с условием `WHERE event_ts BETWEEN ...` прочитает только нужные.

### Плюсы

- **Быстрое удаление старых данных.** `DROP TABLE events_2023_01;` - мгновенно, без fragmentation и WAL на каждую строку.
- **Меньшие индексы** на каждую партицию > больше помещается в кеш.
- **Partition pruning** - planner не трогает партиции, не подходящие под WHERE.
- **Параллельный VACUUM** по партициям.

### Минусы

- **PK должен включать partition key.** Если у тебя глобально-уникальный `id`, не связанный с датой - с партиционированием по дате возникает проблема.
- **Уникальные индексы по колонкам, не включающим partition key**, невозможны без расширений.
- **JOIN между партициями** медленнее - planner делает join каждой партиции отдельно.
- **Миграция существующей таблицы** - не быстрая: часто делают через `pg_partman` или руками через `CREATE TABLE ... PARTITION BY ... + INSERT`.

### Автоматизация

Руками создавать партиции на каждый месяц - скучно. Решения:
- **`pg_partman`** - расширение, автоматически создаёт новые партиции по расписанию и дропает старые.
- Крон/cron-like в приложении, выполняющий `CREATE TABLE ... FOR VALUES FROM ...`.

---

## 2. View (обычное представление)

Просто сохранённый запрос:

```sql
CREATE VIEW active_users AS
SELECT id, email, name
FROM users
WHERE is_deleted = false AND is_blocked = false;
```

`SELECT * FROM active_users` разворачивается планировщиком в оригинальный запрос. Никакого кеша, никакой материализации.

Применение:
- Скрыть сложность запроса за "виртуальной таблицей".
- Фильтр/маска по ролям (через `security_barrier` view).
- Разграничение: разработчикам - view без PII, аналитикам - другой view.

Минус: view не ускоряет запрос. Если исходник медленный - view тоже медленный.

---

## 3. Materialized view

`CREATE MATERIALIZED VIEW` - тот же запрос, но результат **физически сохранён** на диск. Читается как обычная таблица:

```sql
CREATE MATERIALIZED VIEW daily_sales AS
SELECT
    date_trunc('day', created_at) AS day,
    user_id,
    sum(amount) AS total
FROM orders
GROUP BY 1, 2;

CREATE INDEX idx_daily_sales_user ON daily_sales(user_id, day);
```

Запросы к `daily_sales` не пересчитывают агрегат каждый раз.

### Обновление

Данные в materialized view устаревают. Обновление - явное:

```sql
REFRESH MATERIALIZED VIEW daily_sales;
```

По умолчанию `REFRESH` берёт эксклюзивную блокировку - читать во время обновления нельзя. Решение:

```sql
REFRESH MATERIALIZED VIEW CONCURRENTLY daily_sales;
```

Обновляет без блокировки чтения. Требование: у view должен быть уникальный индекс (чтобы Postgres умел diff'ить старое и новое состояние).

Когда обновлять:
- По расписанию (cron, pg_cron) - для аналитики с допустимой задержкой.
- Триггером на исходной таблице - для инвалидации и реактивного обновления. Но это дорого.
- Вручную из админки - для тяжёлых отчётов.

### Когда применять

- Тяжёлая аналитика (`GROUP BY` по миллионам строк), которую строят раз в N минут/часов.
- Кеширование сложных JOIN'ов, чтобы не бить их на каждый запрос.
- Денормализация для read-heavy сценариев.

Альтернатива - **сделать materialized view в виде обычной таблицы и обновлять руками**. Тоньше контроль, можно делать инкрементально.

---

## 4. CTE: WITH-выражения

Common Table Expression - `WITH name AS (...)` перед основным запросом. Три применения:

### Читаемость

Разбить сложный запрос на шаги:

```sql
WITH recent_users AS (
    SELECT id FROM users WHERE created_at > now() - interval '7 days'
),
their_orders AS (
    SELECT u.id AS user_id, count(o.id) AS orders
    FROM recent_users u
    LEFT JOIN orders o ON o.user_id = u.id
    GROUP BY u.id
)
SELECT * FROM their_orders WHERE orders = 0;
```

### DML в CTE

Можно делать INSERT/UPDATE/DELETE в CTE с `RETURNING`:

```sql
WITH deleted AS (
    DELETE FROM sessions
    WHERE expires_at < now()
    RETURNING user_id, token
)
INSERT INTO expired_sessions_log
SELECT user_id, token, now()
FROM deleted;
```

Очень удобно для атомарных "перенёс из одной таблицы в другую" операций.

### Materialized vs не-materialized CTE

До Postgres 12 CTE был **optimization fence**: всегда материализовался и planner не мог "заглянуть внутрь" и применить оптимизации.

С Postgres 12 планировщик сам решает. Явно управлять:

```sql
WITH x AS MATERIALIZED (...)     -- всегда материализуется
WITH x AS NOT MATERIALIZED (...) -- инлайнится
```

Когда принудительно `MATERIALIZED`:
- CTE используется много раз - посчитать один раз выгоднее.
- CTE содержит volatile-функции (`now()`, `random()`), которые не должны выполняться несколько раз.

Когда `NOT MATERIALIZED`:
- Простой фильтр, которым можно "протолкнуть" условия внутрь.

---

## 5. Recursive CTE

Обход иерархий (деревья, графы):

```sql
-- дерево комментариев
WITH RECURSIVE thread AS (
    SELECT id, parent_id, body, 1 AS depth
    FROM comments
    WHERE id = $1  -- корневой комментарий

    UNION ALL

    SELECT c.id, c.parent_id, c.body, t.depth + 1
    FROM comments c
    JOIN thread t ON c.parent_id = t.id
)
SELECT * FROM thread ORDER BY depth, id;
```

Структура:
1. **Anchor** (до `UNION ALL`) - стартовый набор строк.
2. **Recursive part** (после `UNION ALL`) - применяется к предыдущему шагу, пока возвращает строки.

Применения:
- Деревья (комментарии, категории, orgchart).
- Графы (пути, соседи N-го порядка).
- Генерация последовательностей: `WITH RECURSIVE nums AS (SELECT 1 UNION ALL SELECT n+1 FROM nums WHERE n<100) SELECT * FROM nums`.

Опасность: бесконечная рекурсия. Ограничитель:
```sql
... WHERE t.depth < 100
```

Альтернатива для деревьев - хранить `path` через `ltree` или полный path-ancestry в колонке. У каждого подхода свои трейдофф.

---

## 6. Window functions

Функции, работающие над окном строк без схлопывания:

```sql
SELECT
    user_id,
    created_at,
    amount,
    SUM(amount) OVER (PARTITION BY user_id ORDER BY created_at) AS running_total,
    ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY created_at DESC) AS rn,
    LAG(amount) OVER (PARTITION BY user_id ORDER BY created_at) AS prev_amount,
    amount - LAG(amount) OVER (PARTITION BY user_id ORDER BY created_at) AS delta
FROM orders;
```

### Типовые применения

- **Running totals** - нарастающий итог.
- **Ranking** - `ROW_NUMBER()`, `RANK()`, `DENSE_RANK()`.
- **"Последний по дате"** - классика:
  ```sql
  SELECT * FROM (
      SELECT *, ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY created_at DESC) AS rn
      FROM orders
  ) t WHERE rn = 1;
  ```
  Или через `DISTINCT ON` - более читаемый вариант в PG.
- **Дедупликация** - оставить одну строку из группы.
- **Percentiles** через `percent_rank()`, `cume_dist()`.
- **Сравнение с соседом** - `LAG`, `LEAD`.

### Frame clause

Окно может быть и конкретным диапазоном строк:

```sql
SELECT
    created_at,
    amount,
    AVG(amount) OVER (
        ORDER BY created_at
        ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
    ) AS rolling_avg_7
FROM orders;
```

Скользящее среднее по 7 точкам. Очень удобно для временных рядов.

---

## 7. Частые ошибки

1. **Партиционирование "на всякий случай".** Таблица на 10 ГБ партиции не нужны. Сложность растёт, польза призрачна.
2. **Partition key не попал в WHERE.** Partition pruning не сработает, planner пройдёт по всем партициям. `event_ts > now() - interval '1 day'` работает, а `extract(year from event_ts) = 2024` - нет.
3. **Materialized view без индексов.** Она читается как таблица, ей нужны индексы под запросы.
4. **Забыт `CONCURRENTLY` в REFRESH.** Приложение читает из view - и получает таймаут на время REFRESH.
5. **CTE на hot path.** До PG 12 CTE = optimization fence, даже простой `WITH` мог в разы замедлить запрос. С 12 лучше, но проверяй EXPLAIN.
6. **Бесконечная recursive CTE.** Без ограничителя в условии `WHERE`.
7. **Window function там, где хватит `GROUP BY`.** Window тяжелее агрегата - используй только там, где нужны все исходные строки.

---

## 8. Проверь себя

1. Какие типы партиционирования бывают? Когда выбирать RANGE vs HASH?
2. Какое требование к PK у партиционированной таблицы?
3. Что такое partition pruning и от чего он зависит?
4. Почему `DROP PARTITION` быстрее `DELETE WHERE ...`?
5. Чем materialized view отличается от обычной? Когда выбрать первое?
6. Зачем `REFRESH ... CONCURRENTLY` и что для него нужно?
7. Что такое optimization fence у CTE и в каких версиях PG он перестал быть по умолчанию?
8. Приведи пример, где DML в CTE даёт атомарность.
9. Напиши recursive CTE для обхода дерева комментариев.
10. Чем window function отличается от `GROUP BY`? Приведи случай, где нужно именно окно.

---

## Практика

В `go-course-tasks-postgres` пока нет отдельных задач по партициям. Хорошие pet-упражнения:
- Создать партиционированную `events` на месяцы, залить данные, посмотреть через EXPLAIN, что задействуется только нужная партиция.
- Сделать materialized view с аналитикой (количество заказов по дням) и сравнить запросы.

Дальше - [`locks-and-async.md`](./locks-and-async.md): продвинутые сценарии с блокировками и PG как очередь/шина.
