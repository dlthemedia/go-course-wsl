# 11.2. Кеширование: Redis

Кеш ускоряет работу: вместо дорогого запроса к БД возвращаем уже посчитанный результат. Redis - стандартный выбор для распределённого кеша в Go-сервисах.

---

## Подключение и базовые операции

```go
import "github.com/redis/go-redis/v9"

rdb := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
    PoolSize: 10, // пул соединений
})

ctx := context.Background()

// Запись
rdb.Set(ctx, "user:42", mustMarshal(user), 5*time.Minute)

// Чтение
val, err := rdb.Get(ctx, "user:42").Result()
if err == redis.Nil {
    // ключ не найден - cache miss
} else if err != nil {
    // реальная ошибка
}

// Удаление
rdb.Del(ctx, "user:42")
```

---

## Паттерн Cache-Aside

Самый распространённый паттерн: приложение само управляет кешем.

```go
func (s *UserService) GetUser(ctx context.Context, id int) (*User, error) {
    key := fmt.Sprintf("user:%d", id)

    // 1. Смотрим в кеше
    cached, err := s.redis.Get(ctx, key).Bytes()
    if err == nil {
        var user User
        json.Unmarshal(cached, &user)
        return &user, nil // cache hit
    }

    // 2. Cache miss - идём в БД
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 3. Кладём в кеш на 5 минут
    s.redis.Set(ctx, key, mustMarshal(user), 5*time.Minute)
    return user, nil
}

// При изменении - инвалидируем кеш
func (s *UserService) UpdateUser(ctx context.Context, user *User) error {
    if err := s.repo.Update(ctx, user); err != nil {
        return err
    }
    s.redis.Del(ctx, fmt.Sprintf("user:%d", user.ID))
    return nil
}
```

---

## Thundering herd: защита от шторма запросов

Если кеш истёк и сотня горутин одновременно пошла в БД - это называется thundering herd. Решение - single-flight: первый запрос идёт в БД, остальные ждут его результата.

```go
import "golang.org/x/sync/singleflight"

var group singleflight.Group

func (s *UserService) GetUser(ctx context.Context, id int) (*User, error) {
    key := fmt.Sprintf("user:%d", id)

    // Все параллельные запросы с одним ключом получат один результат
    result, err, _ := group.Do(key, func() (any, error) {
        // Только один вызов дойдёт до БД
        user, err := s.repo.FindByID(ctx, id)
        if err != nil {
            return nil, err
        }
        s.redis.Set(ctx, key, mustMarshal(user), 5*time.Minute)
        return user, nil
    })

    if err != nil {
        return nil, err
    }
    return result.(*User), nil
}
```

---

## Структуры данных Redis

Redis - не просто key-value. Используй правильную структуру:

```go
// Список (очередь/стек)
rdb.LPush(ctx, "queue:emails", email)
rdb.RPop(ctx, "queue:emails")

// Множество (уникальные элементы)
rdb.SAdd(ctx, "online:users", userID)
rdb.SCard(ctx, "online:users") // количество онлайн

// Sorted set (рейтинги, очереди с приоритетом)
rdb.ZAdd(ctx, "leaderboard", redis.Z{Score: float64(score), Member: userID})
rdb.ZRevRange(ctx, "leaderboard", 0, 9) // топ 10

// Hash (объект с полями)
rdb.HSet(ctx, "session:abc", "user_id", 42, "expires_at", time.Now().Unix())
rdb.HGet(ctx, "session:abc", "user_id")
```

---

## Атомарные операции и Lua-скрипты

Операция "прочитай-проверь-запиши" небезопасна без атомарности. Redis гарантирует атомарность Lua-скриптов:

```go
// Атомарный инкремент счётчика с установкой TTL при первом вызове
script := redis.NewScript(`
    local count = redis.call("INCR", KEYS[1])
    if count == 1 then
        redis.call("EXPIRE", KEYS[1], ARGV[1])
    end
    return count
`)

count, err := script.Run(ctx, rdb, []string{"rate:ip:1.2.3.4"}, 60).Int()
```

---

## Рабочий пример

```bash
cd example
docker compose up -d redis
go run main.go
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `11-distributed/11.2-caching/tasks/`.

### Задание 1 - Cache-Aside с инвалидацией

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/11-distributed/11.2-caching/tasks/task01/) есть сервис товаров с медленным репозиторием (имитация через `time.Sleep`). Добавь кеширование через Redis. Убедись что повторный запрос быстрее. Реализуй инвалидацию при обновлении.

### Задание 2 - Rate limiter на Redis

Реализуй rate limiter который работает корректно при нескольких инстансах сервиса (через Lua-скрипт в Redis). Ограничение: 10 запросов в минуту на user ID.

---

## Cache-Aside паттерн: визуально

```mermaid
flowchart TD
    A["GET /product/42"] --> S[Service]
    S --> RG{Redis.Get}
    RG -->|"HIT ✓"| Ret[вернуть результат]
    RG -->|"MISS ✕"| DB[DB.Query]
    DB --> RS["Redis.Set(TTL)"]
    RS --> Ret2[вернуть результат]
```

При `UPDATE`/`DELETE` вызывай `Redis.Del(key)` для инвалидации.

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-redis](https://github.com/Go-Courses-Tasks/go-course-tasks-redis)** - задачи по Redis:

```
Что внутри:
• Базовые команды: SET / GET / TTL, атомарный счётчик
• Distributed lock (SET NX PX)
• Структуры данных: списки, хеши, sorted sets
• Cache-Aside с TTL
• Rate limiter с фиксированным окном (INCR + EXPIRE)
• Pub/Sub
• Redis Sentinel: подключение и обработка failover
```
