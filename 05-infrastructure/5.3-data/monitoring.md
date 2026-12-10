# Мониторинг PostgreSQL

В продакшне мало "знать SQL" - надо уметь понять, что происходит в живой базе прямо сейчас: кто выполняет запросы, кто блокирует кого, какие таблицы растут, какие запросы тормозят.

Все ответы - в системных представлениях `pg_stat_*` и `pg_*`. На собесе любят спрашивать "как бы ты быстро понял, что с БД не так в проде?".

---

## 1. Что сейчас выполняется - pg_stat_activity

Главное представление для диагностики. Одна строка = одно соединение (backend):

```sql
SELECT
    pid,
    usename,
    application_name,
    client_addr,
    state,
    wait_event_type,
    wait_event,
    now() - xact_start AS xact_age,
    now() - query_start AS query_age,
    query
FROM pg_stat_activity
WHERE state != 'idle'
ORDER BY query_start;
```

### На что смотреть

- **`state`:**
  - `active` - выполняет запрос прямо сейчас.
  - `idle` - соединение открыто, ничего не делает.
  - `idle in transaction` - **главный источник проблем**. Транзакция открыта, ничего не выполняется (клиент что-то делает у себя, забыл закоммитить, завис). Держит блокировки и снапшот MVCC, мешает VACUUM.
  - `idle in transaction (aborted)` - транзакция получила ошибку и ждёт ROLLBACK.
- **`wait_event_type` / `wait_event`** - чего ждёт: блокировки (`Lock`), IO (`IO`), другого клиента (`Client`).
- **`xact_age`** - сколько уже идёт текущая транзакция. Открытые транзакции дольше минуты обычно подозрительны.
- **`query_age`** - сколько длится текущий запрос.

### Долгие запросы и транзакции

```sql
-- запросы дольше 1 минуты
SELECT pid, now() - query_start AS duration, state, query
FROM pg_stat_activity
WHERE state = 'active' AND now() - query_start > interval '1 minute'
ORDER BY duration DESC;

-- транзакции дольше 5 минут
SELECT pid, state, now() - xact_start AS xact_age, query
FROM pg_stat_activity
WHERE xact_start < now() - interval '5 minutes'
ORDER BY xact_age DESC;
```

### Убийство запроса

```sql
SELECT pg_cancel_backend(12345);    -- мягкая отмена, send SIGINT
SELECT pg_terminate_backend(12345); -- жёсткое завершение соединения
```

Сначала `pg_cancel_backend` - запрос остановится, соединение останется (клиент получит ошибку). Если не помогло - `pg_terminate_backend`.

В проде не убивают всё подряд - убивают конкретный PID, предварительно поняв, что делает.

---

## 2. Блокировки - pg_locks + pg_stat_activity

Классический запрос "кто кого блокирует":

```sql
SELECT
    blocked.pid   AS blocked_pid,
    blocked.query AS blocked_query,
    blocking.pid  AS blocking_pid,
    blocking.query AS blocking_query,
    now() - blocked.query_start AS waiting_since
FROM pg_stat_activity blocked
JOIN pg_stat_activity blocking
    ON blocking.pid = ANY(pg_blocking_pids(blocked.pid))
WHERE blocked.wait_event_type = 'Lock';
```

`pg_blocking_pids(pid)` возвращает массив PID'ов, которые блокируют указанный процесс. Идеально для "почему моя транзакция висит".

---

## 3. Медленные запросы исторически - pg_stat_statements

Расширение (стандартное; чтобы оно заработало, библиотеку нужно добавить в `shared_preload_libraries` и перезапустить PostgreSQL - пример конфига в конце файла):

```sql
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
```

Хранит агрегированную статистику по каждому шаблону запроса (константы заменяются на `$1`, `$2`):

```sql
SELECT
    round(total_exec_time::numeric, 2) AS total_ms,
    calls,
    round(mean_exec_time::numeric, 2) AS avg_ms,
    round((100 * total_exec_time / sum(total_exec_time) OVER ())::numeric, 2) AS pct,
    query
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 20;
```

На что смотреть:
- **Top by `total_exec_time`** - запросы, на которые ушло больше всего времени суммарно. Часто это "не самый медленный запрос, но выполняется 1000 раз в секунду".
- **Top by `mean_exec_time`** - самые медленные в среднем. Редкие тяжёлые выгрузки.
- **Top by `calls`** - самые частые. Кандидаты для кеширования.
- **`rows`** - сколько строк вернул. Подозрительно, если какой-то запрос возвращает миллионы и это эндпоинт API.

### Сброс статистики

```sql
SELECT pg_stat_statements_reset();
```

Перед замером оптимизации - сбрасываешь, ждёшь час, смотришь.

---

## 4. Размеры таблиц и индексов

```sql
-- топ таблиц по размеру
SELECT
    schemaname,
    tablename,
    pg_size_pretty(pg_relation_size(schemaname || '.' || tablename)) AS table_size,
    pg_size_pretty(pg_indexes_size(schemaname || '.' || tablename)) AS indexes_size,
    pg_size_pretty(pg_total_relation_size(schemaname || '.' || tablename)) AS total_size
FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
ORDER BY pg_total_relation_size(schemaname || '.' || tablename) DESC
LIMIT 20;

-- размер БД целиком
SELECT pg_size_pretty(pg_database_size(current_database()));
```

- `pg_relation_size` - только heap таблицы.
- `pg_indexes_size` - все индексы таблицы.
- `pg_total_relation_size` - heap + индексы + TOAST.

### Индексы по размеру

```sql
SELECT
    schemaname,
    relname AS table,
    indexrelname AS index,
    pg_size_pretty(pg_relation_size(indexrelid)) AS size,
    idx_scan
FROM pg_stat_user_indexes
ORDER BY pg_relation_size(indexrelid) DESC
LIMIT 20;
```

Плюс `idx_scan` = 0 в течение долгого времени - кандидат на удаление.

---

## 5. Раздувание (bloat)

Мёртвые версии строк, которые ещё не почищены VACUUM.

```sql
SELECT
    relname,
    n_live_tup,
    n_dead_tup,
    round(100.0 * n_dead_tup / NULLIF(n_live_tup + n_dead_tup, 0), 2) AS dead_pct,
    last_autovacuum,
    last_autoanalyze
FROM pg_stat_user_tables
WHERE n_dead_tup > 1000
ORDER BY n_dead_tup DESC
LIMIT 20;
```

`dead_pct > 20%` - повод проверить, что с autovacuum.

Для точного подсчёта bloat (с учётом TOAST и индексов) используют запросы из pgexperts/pg_toolkit или расширение `pgstattuple`.

---

## 6. Активность на таблицах

```sql
SELECT
    relname,
    seq_scan,     -- сколько раз делали Seq Scan
    seq_tup_read, -- сколько строк прочитали при Seq Scan
    idx_scan,     -- сколько Index Scan'ов
    idx_tup_fetch,-- сколько строк через индекс
    n_tup_ins, n_tup_upd, n_tup_del
FROM pg_stat_user_tables
ORDER BY seq_scan DESC
LIMIT 20;
```

Высокий `seq_scan` на большой таблице = кандидат на индекс.

Соотношение `idx_scan / seq_scan`:
- Для read-heavy таблиц должно быть высоким.
- Для append-only лог-таблиц (куда только пишут, редко читают) может быть низким - это нормально.

---

## 7. Кеш - pg_statio_*

```sql
SELECT
    relname,
    heap_blks_read,
    heap_blks_hit,
    round(100.0 * heap_blks_hit / NULLIF(heap_blks_hit + heap_blks_read, 0), 2) AS hit_ratio
FROM pg_statio_user_tables
ORDER BY heap_blks_read DESC
LIMIT 20;
```

- `heap_blks_read` - прочитано с диска.
- `heap_blks_hit` - прочитано из кеша (shared_buffers).
- `hit_ratio` ниже 95% - либо кеш мал, либо запросы гуляют по холодным страницам.

Аналогично `pg_statio_user_indexes` - для индексов.

---

## 8. Репликация - pg_stat_replication

Для просмотра слэйвов:

```sql
SELECT
    application_name,
    client_addr,
    state,
    pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), sent_lsn))  AS send_bytes,
    pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), write_lsn)) AS write_bytes,
    pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), flush_lsn)) AS flush_bytes,
    pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn)) AS replay_bytes
FROM pg_stat_replication;
```

Полезные поля:
- `state` - `streaming` - ок, `catchup` - догоняет.
- `replay_bytes` - вычислили сами: на сколько байт WAL реплика отстала от мастера.
- `replay_lag` - встроенная колонка `pg_stat_replication`: на сколько **времени** (тип `interval`) реплика отстала.
- `sync_state` - `sync`/`async` (в синхронной репликации мастер ждёт flush на реплике перед commit'ом).

На мониторинге прода: alert по `replay_bytes > 100MB` или по `replay_lag` в секундах.

---

## 9. Autovacuum

```sql
SELECT
    relname,
    last_vacuum,
    last_autovacuum,
    last_analyze,
    last_autoanalyze,
    autovacuum_count,
    autoanalyze_count,
    n_dead_tup,
    n_live_tup
FROM pg_stat_user_tables
ORDER BY last_autovacuum NULLS FIRST
LIMIT 20;
```

Строки с `last_autovacuum IS NULL` на большой таблице - autovacuum никогда не ходил, что-то настроено не так.

Для точечной настройки на конкретную таблицу:

```sql
ALTER TABLE huge_table SET (
    autovacuum_vacuum_scale_factor = 0.05,   -- vacuum при 5% dead tuples
    autovacuum_vacuum_cost_limit = 1000      -- агрессивнее чистит
);
```

---

## 10. Что делать по инциденту "база тормозит"

Чеклист:

1. **`pg_stat_activity`** - кто сейчас активен, сколько идут запросы, кто в `idle in transaction`. Убить висящее если уверен.
2. **`pg_blocking_pids`** - кто кого блокирует.
3. **`pg_stat_statements`** - что сожгло больше всего времени за последний час (если сбрасывал).
4. **`pg_stat_user_tables`** - есть ли аномальная активность на конкретной таблице.
5. **Размеры** - не переполнен ли диск. `df -h` на хосте + `pg_database_size`.
6. **Репликация** - не отстала ли реплика.
7. **Autovacuum** - не висит ли vacuum на большой таблице (если да - не трогай, либо дождись, либо поднимай `maintenance_work_mem`).
8. **Логи** - `/var/log/postgresql/postgresql.log`, искать `ERROR`, `FATAL`, `deadlock`.

Поверх этого уже смотришь метрики на дашбордах (p99 запросов, RPS, connection count, cache hit ratio) - но они должны быть заранее настроены.

---

## 11. Полезные расширения для мониторинга

- **`pg_stat_statements`** - must have, как обсуждали.
- **`pgstattuple`** - точный bloat по таблицам/индексам.
- **`pg_buffercache`** - что сейчас лежит в shared_buffers.
- **`pg_stat_kcache`** - статистика по CPU/IO per-query (нужна установка).
- **`pg_wait_sampling`** - sampling wait events, чтобы понять, чего ждут запросы.
- **`auto_explain`** - записывает план для медленных запросов прямо в лог.

Настройка в `postgresql.conf`:
```
shared_preload_libraries = 'pg_stat_statements,auto_explain'
auto_explain.log_min_duration = 500ms
auto_explain.log_analyze = on
```

---

## 12. Интеграция с Prometheus и Grafana

Стандартная связка:
- **`postgres_exporter`** - экспортирует `pg_stat_*` в Prometheus.
- Grafana dashboards - есть готовые (ID 9628, 455 и другие). Показывают RPS, p95/p99 запросов, connection count, cache hit, replication lag.
- Алерты: `replay_lag > 100MB`, `active_connections > max_connections * 0.8`, `cache_hit_ratio < 0.95`.

Для детального анализа медленных запросов - **`pgBadger`** (парсит текстовые логи и делает HTML-отчёт).

---

## 13. Частые ошибки

1. **`DROP TABLE pg_stat_activity`.** Шутка. Но новички иногда пугаются его размера - это **view**, не таблица.
2. **`pg_terminate_backend` без понимания.** Убил сессию в середине большого INSERT - откат гигантской транзакции может занять больше, чем её выполнение.
3. **Monitoring без `pg_stat_statements`.** После инцидента нет истории "какие запросы тормозили в момент X".
4. **Все алерты на dead_pct.** На write-heavy таблицах 30% dead - нормально между vacuum'ами. Алерт должен быть на отсутствие vacuum, а не на сами dead tuples.
5. **`VACUUM FULL` в проде.** Эксклюзивная блокировка, таблица стоит. Альтернатива - `pg_repack`.
6. **Монитор коннектов без лимита.** Забыл закрыть `rows` - и через неделю закончились соединения.

---

## 14. Проверь себя

1. Что показывает `pg_stat_activity`? Чем опасен `idle in transaction`?
2. Как найти "кто кого блокирует"?
3. Чем `pg_cancel_backend` отличается от `pg_terminate_backend`?
4. Что такое `pg_stat_statements`, как его включить и что с ним делать?
5. Как измерить размер таблицы и её индексов отдельно?
6. Как найти неиспользуемые индексы?
7. Что такое `dead_pct` и когда он опасен?
8. Как понять, попадает ли запрос в кеш (shared_buffers)?
9. Что такое `replay_lag` и когда по нему алертить?
10. Чеклист "база тормозит, с чего начать".

---

## Что дальше

Ты на финише - у тебя есть полный путь от "что такое транзакция" до "как разобрать инцидент в проде". Дальше:

1. **Практика.** Репозиторий [`go-course-tasks-postgres`](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres), особенно `05-advanced/` и `04-indexes/`.
2. **Свой pet-проект** с реальной схемой: миграции через `goose`, запросы через `sqlc`/`pgx`, `pg_stat_statements` включён.
3. **Чтение:** [PostgreSQL Internals](https://postgrespro.com/community/books/internals) (на русском, бесплатно) - самая глубокая книга по PG. Плюс [use-the-index-luke.com](https://use-the-index-luke.com/) по индексам.
4. **Посмотри в ваш прод.** Зайди в `pg_stat_statements` рабочего сервиса, найди top-5 тяжёлых запросов, пойми, почему они такие.

Возвращайся к этим файлам по мере надобности - они сделаны как справочник, не как линейная книга. Удачи на собесах.
