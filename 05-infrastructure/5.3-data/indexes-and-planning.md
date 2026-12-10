# Индексы и планирование запросов

Индекс - это вспомогательная структура данных, которая ускоряет поиск строк по условию. Без индексов база вынуждена читать всю таблицу целиком. С индексами - находит нужное за O(log n) или быстрее.

Но индексы не бесплатны: они занимают место, замедляют запись и могут "не сработать" в самый нужный момент.

---

## 1. Как база находит строки: Seq Scan vs Index Scan

Два базовых способа доступа к данным:

**Sequential Scan** - читает все страницы таблицы подряд. Фильтрует в памяти. Хорош для маленьких таблиц и запросов, которые возвращают большой процент строк.

**Index Scan** - идёт по индексу, находит нужные `ctid` (физические адреса строк), потом читает строки из heap. Хорош для запросов с высокой селективностью (возвращают малую долю строк).

**Index Only Scan** - если все нужные колонки есть в самом индексе, можно не лезть в heap. Работает только для страниц, где `visibility map` говорит "все версии строк видимы всем". Требует регулярного `VACUUM`.

**Bitmap Heap Scan** - гибрид: сначала собирает по индексу битмап страниц, потом читает их последовательно. Эффективно, когда нужно много строк, но не вся таблица.

---

## 2. Типы индексов

### B-tree (дефолт)

Сбалансированное дерево. Поддерживает:
- равенство: `=`, `IN`
- неравенство: `<`, `<=`, `>`, `>=`
- сортировку: `ORDER BY col`
- ведущий префикс у `LIKE`: `LIKE 'foo%'` - работает, если база создана с локалью `C` или индекс построен с классом операторов `text_pattern_ops`; `LIKE '%foo'` - нет

Подходит для 90% случаев. Если не знаешь, какой индекс ставить - ставь B-tree.

```sql
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_orders_user_created ON orders(user_id, created_at DESC);
```

### Hash

Только равенство `=`. Когда-то был медленнее B-tree из-за отсутствия WAL, с PG 10 - полноценный. Всё равно редко используется: B-tree для равенства почти так же быстр, а умеет больше.

### GIN (Generalized Inverted iNdex)

Для "многозначных" полей: массивы, JSONB, tsvector (full-text search). Позволяет быстро находить "какие строки содержат элемент X".

```sql
CREATE INDEX idx_posts_tags ON posts USING gin(tags);
SELECT * FROM posts WHERE tags @> ARRAY['go', 'postgres'];

CREATE INDEX idx_events_data ON events USING gin(data jsonb_path_ops);
SELECT * FROM events WHERE data @> '{"type": "click"}';
```

Трейдофф: запись в GIN медленнее, чем в B-tree (иногда заметно).

### GiST (Generalized Search Tree)

Фреймворк индексов для "необычных" типов: геоданные (PostGIS), range-типы (`tsrange`, `int4range`), trigram.

```sql
CREATE INDEX idx_bookings_period ON bookings USING gist(period);
SELECT * FROM bookings WHERE period && tsrange('2024-01-01', '2024-01-31');
```

### BRIN (Block Range INdex)

Хранит не "где каждая строка", а "минимум и максимум в блоке страниц". Очень компактный. Работает только если данные **физически упорядочены** (обычно по времени вставки).

Идеально для append-only таблиц: логи, события, метрики. Индекс в 100-1000 раз меньше, чем B-tree, но запрос точечный медленнее.

```sql
CREATE INDEX idx_events_ts ON events USING brin(event_ts);
```

### SP-GiST, bloom

SP-GiST - для нерегулярных данных, используется реже. Bloom - для запросов с комбинацией равенств по многим колонкам (часто в DWH).

---

## 3. Композитные индексы

Индекс по нескольким колонкам: `(a, b, c)`. Правило: он работает для запросов, где условия идут слева направо.

```sql
CREATE INDEX idx ON orders(user_id, created_at DESC);
```

Работает для:
- `WHERE user_id = 1`
- `WHERE user_id = 1 ORDER BY created_at DESC`
- `WHERE user_id = 1 AND created_at > '2024-01-01'`

Не работает (как хотелось бы) для:
- `WHERE created_at > '2024-01-01'` - ведущая колонка `user_id` не в условии

Порядок условий в тексте запроса роли не играет: `WHERE created_at = X AND user_id = Y` даёт тот же план, что и `WHERE user_id = Y AND created_at = X`. Левостороннее правило - про порядок колонок в индексе, а не про текст запроса.

Правило: **ведущая колонка - та, по которой чаще всего фильтруешь точно**.

---

## 4. Partial index - индекс с условием

Если часто запрашиваешь только часть таблицы - индексируй только её:

```sql
CREATE INDEX idx_orders_active ON orders(user_id)
WHERE status IN ('new', 'processing');
```

Плюсы:
- В 10-100 раз меньше.
- Запись в индекс происходит только для строк, подходящих под условие.
- Planner автоматически использует его для запросов с совместимым `WHERE`.

Антипаттерн: partial index с условием, которого никогда нет в запросе. Planner не угадает, что условия совместимы - индекс не используется.

---

## 5. Covering index / INCLUDE

С Postgres 11 можно добавлять в индекс колонки, по которым не ищут, но которые нужны в SELECT:

```sql
CREATE INDEX idx_users_email ON users(email) INCLUDE (name, created_at);

SELECT name, created_at FROM users WHERE email = 'x@y.com';
-- потенциальный Index Only Scan, не лезем в heap
```

Плюс: избегаем похода в heap. Минус: индекс толще.

---

## 6. Expression index

Индекс по выражению, а не по колонке:

```sql
CREATE INDEX idx_users_lower_email ON users(lower(email));

-- работает:
SELECT * FROM users WHERE lower(email) = 'foo@bar.com';

-- НЕ работает без индекса по функции:
SELECT * FROM users WHERE email = 'foo@bar.com';  -- если все хранится с разным регистром
```

Частый кейс - case-insensitive поиск, поиск по `date_trunc('day', ts)`, по `jsonb_field->>'key'`.

---

## 7. Full-text search

Для поиска по словам/фразам нужен `tsvector` + GIN:

```sql
ALTER TABLE articles ADD COLUMN search tsvector
    GENERATED ALWAYS AS (to_tsvector('russian', title || ' ' || body)) STORED;
CREATE INDEX idx_articles_search ON articles USING gin(search);

SELECT * FROM articles
WHERE search @@ plainto_tsquery('russian', 'postgres индексы');
```

Работает неплохо для простых сценариев. Если нужно ранжирование, опечатки, synonyms - обычно ставят ElasticSearch/Meilisearch рядом.

---

## 8. Проблемы с ORDER BY и индексами

`ORDER BY` с подходящим индексом читается "бесплатно" (данные уже отсортированы). Без индекса - сортировка отдельным этапом.

Подводные камни:

### Направление сортировки

```sql
CREATE INDEX idx ON orders(created_at);  -- ASC по умолчанию

SELECT * FROM orders ORDER BY created_at DESC LIMIT 10;
```

Работает - Postgres умеет читать B-tree задом наперёд.

В композитном индексе направления должны совпадать с запросом во всех колонках или быть противоположными во всех. Индекс `(a ASC, b DESC)` подходит и для `ORDER BY a ASC, b DESC`, и для `ORDER BY a DESC, b ASC` (его прочитают задом наперёд). А вот `ORDER BY a ASC, b ASC` не совпадает ни с прямым, ни с обратным порядком - появится отдельная сортировка.

Лечится индексом, направления которого повторяют запрос:
```sql
CREATE INDEX idx ON orders(user_id ASC, created_at DESC); -- для ORDER BY user_id ASC, created_at DESC
```

### `ORDER BY ... LIMIT N` - частая ловушка

```sql
SELECT * FROM events
WHERE user_id = 1
ORDER BY created_at DESC
LIMIT 10;
```

Если индекса `(user_id, created_at DESC)` нет, planner может:
1. Взять индекс по `user_id`, собрать все события (миллион), отсортировать, взять 10. Медленно.
2. Сделать Seq Scan + сортировку. Ещё медленнее.

Решение - композитный индекс под сценарий.

### NULL в сортировке

По умолчанию в PG `NULLS LAST` для `ASC` и `NULLS FIRST` для `DESC`. Если нужно наоборот - индекс надо создавать с `NULLS FIRST/LAST` явно, иначе сортировка не пойдёт по индексу.

---

## 9. Когда индекс НЕ помогает

Даже если индекс есть, planner может его не использовать. Почему:

1. **Функция от колонки.** `WHERE lower(email) = 'x'` - обычный индекс по `email` не работает. Нужен expression index.
2. **Приведение типа или функция у самой колонки.** `WHERE created_at::date = '2024-01-01'` - обычный индекс по `created_at` не используется. А вот нетипизированный литерал в `WHERE id = '42'` PostgreSQL сам приведёт к типу колонки, индекс останется.
3. **Ведущий wildcard.** `LIKE '%foo'` - B-tree не поможет. Нужен trigram-индекс через `pg_trgm`.
4. **Низкая селективность.** Если запрос возвращает 40% строк - planner выберет Seq Scan, и будет прав.
5. **Маленькая таблица.** До 1000 строк планировщик почти всегда берёт Seq Scan.
6. **Устаревшая статистика.** `ANALYZE` давно не гонялся, planner думает, что таблица маленькая - хотя там миллионы.
7. **`OR` на разные колонки.** `WHERE a = 1 OR b = 2` с индексами на `a` и на `b` - planner иногда делает два index scan и объединяет через Bitmap Or, но не всегда.
8. **Много NULL.** Обычный B-tree хранит NULL, так что по условию `IS NULL` индекс работает. Но если NULL - почти все строки, условие невыборочное, и planner справедливо выберет Seq Scan.

Диагностика - всегда через `EXPLAIN ANALYZE`.

---

## 10. EXPLAIN и EXPLAIN ANALYZE

`EXPLAIN` - показывает план без выполнения (только оценки).
`EXPLAIN ANALYZE` - реально выполняет запрос и показывает и оценки, и реальные цифры.

```
EXPLAIN (ANALYZE, BUFFERS) 
SELECT * FROM orders WHERE user_id = 123 ORDER BY created_at DESC LIMIT 10;
```

Пример плана:

```
Limit  (cost=0.43..8.47 rows=10 width=48) (actual time=0.023..0.045 rows=10 loops=1)
  Buffers: shared hit=4
  ->  Index Scan using idx_orders_user_created on orders
        (cost=0.43..805.43 rows=1000 width=48)
        (actual time=0.022..0.043 rows=10 loops=1)
        Index Cond: (user_id = 123)
Planning Time: 0.120 ms
Execution Time: 0.067 ms
```

Читаем сверху вниз, но выполняется **снизу вверх**:
1. Самый вложенный узел делает работу первым.
2. `cost=start..total` - оценка planner в условных единицах.
3. `rows=X` в EXPLAIN - оценка. В ANALYZE - реальное число.
4. `actual time=start..end` - реальное время в мс.
5. `loops=N` - сколько раз узел выполнился (важно для вложенных циклов).
6. `Buffers: shared hit=X read=Y` - сколько страниц нашли в shared_buffers vs пришлось читать с диска.

### На что смотреть

- **Оценка rows сильно расходится с реальностью** - статистика устарела, `ANALYZE имя_таблицы`.
- **Seq Scan на большой таблице** - не хватает индекса или он не подошёл.
- **Nested Loop с большим `loops`** - плохой план для big join, хочется Hash Join.
- **`Rows Removed by Filter`** - достали лишних строк и отфильтровали в памяти. Индекс по другому условию вернул бы меньше.
- **`external merge Disk: ...kB`** - сортировка не поместилась в `work_mem`, пишется на диск. Увеличь `work_mem` или добавь подходящий индекс.

---

## 11. Типы JOIN и их выбор planner'ом

- **Nested Loop** - для каждой строки из внешней таблицы ищет совпадения во внутренней. Быстр, если внутренняя таблица маленькая или есть индекс для join-условия.
- **Hash Join** - строит хеш-таблицу по меньшей стороне, итерирует по большей. Лучший выбор для big × big без подходящего индекса.
- **Merge Join** - если обе стороны отсортированы по join-ключу (или есть индекс), идём по обеим как zipper. Часто встречается при join больших сортированных датасетов.

Planner выбирает сам. Влиять на выбор можно:
- статистикой (`ANALYZE`),
- настройками `work_mem`, `enable_nestloop` и др.,
- иногда - переписыванием запроса.

Ручные хинты через `pg_hint_plan` - крайняя мера.

### LATERAL JOIN

Позволяет во внутреннем запросе ссылаться на колонки внешней таблицы:

```sql
SELECT u.id, u.name, last_order.created_at
FROM users u,
LATERAL (
    SELECT created_at FROM orders o
    WHERE o.user_id = u.id
    ORDER BY created_at DESC
    LIMIT 1
) AS last_order;
```

Без LATERAL такое делается через window functions, но LATERAL иногда читабельнее и (при хорошем индексе) быстрее.

---

## 12. Когда индексы - проблема

Больше индексов - не значит лучше:
- Каждый `INSERT`/`UPDATE` обновляет все индексы таблицы. Запись замедляется линейно.
- Индексы занимают место и кеш.
- На одной колонке 5 индексов "на всякий случай" - почти всегда плохо.

Как понять, какие индексы не используются:

```sql
SELECT schemaname, relname, indexrelname, idx_scan
FROM pg_stat_user_indexes
WHERE idx_scan = 0
ORDER BY pg_relation_size(indexrelid) DESC;
```

`idx_scan = 0` за долгий период - кандидат на удаление.

---

## 13. Проверь себя

1. Чем Index Scan отличается от Index Only Scan? При каком условии возможен второй?
2. Когда B-tree не работает с `LIKE`? Что использовать вместо?
3. Какой индекс поставить на `ORDER BY created_at DESC LIMIT 10 WHERE user_id = X`?
4. Зачем partial index? Приведи пример.
5. Зачем `INCLUDE` в индексе?
6. Что такое expression index и когда он нужен?
7. Чем GIN отличается от B-tree и когда его брать?
8. Почему "на всякий случай" не ставят индексы на все колонки?
9. Как понять, что planner выбрал плохой план из-за устаревшей статистики?
10. Как найти неиспользуемые индексы?
11. Что такое `LATERAL JOIN` и когда он читабельнее обычного JOIN?
12. Если `EXPLAIN` показывает `cost=...`, а `EXPLAIN ANALYZE` - `actual time=...`, на что смотреть в первую очередь при тормозах?

---

## Практика

В `go-course-tasks-postgres`:

- [`04-indexes/task01`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/04-indexes/task01) - B-tree и partial, замер через EXPLAIN ANALYZE.
- [`04-indexes/task02`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres/tree/main/04-indexes/task02) - GIN для JSONB, GiST для range.

Дальше - [`storage-internals.md`](./storage-internals.md): что физически происходит внутри Postgres.
