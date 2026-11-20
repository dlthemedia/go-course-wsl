# 4.6. Продвинутые паттерны конкурентности

Этот раздел собирает именованные паттерны, которые часто встречаются в production-коде и на собеседованиях уровня Middle+. Базовые примитивы (горутины, каналы, мьютексы) предполагаются знакомыми - см. 4.1–4.3.

---

## Pipeline с отменой через context

В 4.2 мы собирали pipeline `generate > square > filter`, но без отмены - если `main` выйдет раньше, этапы застрянут на записи в канал. Production-версия пробрасывает `context.Context` через все этапы:

```go
func generate(ctx context.Context, nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            select {
            case out <- n:
            case <-ctx.Done():
                return // прерываем отправку
            }
        }
    }()
    return out
}

func square(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            select {
            case out <- n * n:
            case <-ctx.Done():
                return
            }
        }
    }()
    return out
}
```

**Правило:** каждая **запись** в канал и каждая **долгая операция** оборачивается в `select` с `<-ctx.Done()`. Чтение через `range` само завершится, когда входной канал закроется - это получается каскадно.

---

## or-done-channel: удобная обёртка

Часто в цепочке этапов много `select { case <-done: return; case v := <-in: ... }`. Вспомогательная функция `orDone` делает это чище:

```go
func orDone[T any](done <-chan struct{}, c <-chan T) <-chan T {
    out := make(chan T)
    go func() {
        defer close(out)
        for {
            select {
            case <-done:
                return
            case v, ok := <-c:
                if !ok {
                    return
                }
                select {
                case out <- v:
                case <-done:
                    return
                }
            }
        }
    }()
    return out
}
```

Использование:

```go
for v := range orDone(ctx.Done(), in) {
    process(v) // обычный for-range, но с автоматической отменой
}
```

Трейдоф: ещё одна горутина на каждую точку использования. Используй там, где читаемость важнее чем лишняя копия.

---

## Bounded parallelism: ограниченный fan-out

Задача - обработать миллион элементов параллельно, но не более 10 одновременно. Просто `go f(item)` в цикле создаст миллион горутин - пожирание памяти и thrashing. Нужно ограничивать "в полёте" всегда не более N горутин. Три способа:

### Через семафор на канале

```go
func processBounded(items []Item, limit int) {
    sem := make(chan struct{}, limit)
    var wg sync.WaitGroup

    for _, item := range items {
        item := item
        sem <- struct{}{} // блокирует, если уже limit активных
        wg.Add(1)
        go func() {
            defer wg.Done()
            defer func() { <-sem }()
            process(item)
        }()
    }
    wg.Wait()
}
```

### Через errgroup.SetLimit (предпочтительнее)

```go
func processBounded(ctx context.Context, items []Item) error {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(10)
    for _, item := range items {
        item := item
        g.Go(func() error { return process(ctx, item) })
    }
    return g.Wait()
}
```

Второй вариант короче, ловит ошибки, автоматически отменяет контекст при первой ошибке. Выбирай его по умолчанию.

### Через `golang.org/x/sync/semaphore` (с весами)

Когда задачи потребляют **разное количество ресурсов** - например, парсинг файлов 10 МБ и 100 МБ делит 500 МБ памяти:

```go
import "golang.org/x/sync/semaphore"

sem := semaphore.NewWeighted(500) // 500 МБ бюджет
for _, file := range files {
    weight := int64(file.SizeMB)
    if err := sem.Acquire(ctx, weight); err != nil { return err }
    go func(f File) {
        defer sem.Release(weight)
        parse(f)
    }(file)
}
```

---

## Singleflight: дедупликация запросов

**Проблема**: 1000 горутин одновременно идут за одним ключом в кеш. Кеш пуст > 1000 одинаковых запросов в БД (thundering herd) > БД падает.

**Решение**: если есть параллельный запрос с тем же ключом - не запускай второй, дождись результата первого.

```go
import "golang.org/x/sync/singleflight"

var g singleflight.Group

func getUser(id int) (*User, error) {
    key := fmt.Sprintf("user:%d", id)
    v, err, shared := g.Do(key, func() (any, error) {
        return fetchFromDB(id) // вызовется ровно один раз для всех параллельных Do
    })
    _ = shared // true, если результат был получен от "чужого" вызова
    if err != nil {
        return nil, err
    }
    return v.(*User), nil
}
```

Все параллельные вызовы `g.Do("user:42", ...)` получат **один и тот же результат** от одного похода в БД. Классика для read-through кеша.

> Реализация вручную - задача [03-patterns/task05](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task05).

---

## Rate limiter: Token bucket

Ограничить частоту операций (API calls, DB запросы) - не более `N` в секунду.

### Готовый: `golang.org/x/time/rate`

```go
import "golang.org/x/time/rate"

limiter := rate.NewLimiter(rate.Limit(10), 20) // 10 req/s, burst 20

for _, req := range requests {
    if err := limiter.Wait(ctx); err != nil {
        return err // ctx отменён
    }
    process(req)
}
```

- `rate.Limit(N)` - средний rate
- `burst` - максимум "накопленных" токенов; позволяет краткие всплески
- `Wait(ctx)` блокирует, пока токен не станет доступен, или пока не отменится контекст
- `Allow()` - неблокирующая версия: вернёт `false`, если токенов нет

### Свой token bucket (суть алгоритма)

```
              ┌─────────────────────┐
   refill  >  │ • • •     ···   •   │  ←  take
 (N/сек)      └─────────────────────┘
              bucket (capacity = burst)
```

- В ведро капают токены со скоростью `N` в секунду (до максимума `burst`)
- Каждая операция забирает 1 токен
- Если токенов нет - ждём или отказываем

См. задачу [03-patterns/task02](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task02).

---

## Fan-in с сохранением порядка

Базовый `merge` через WaitGroup - не сохраняет порядок элементов (см. 4.2). Если нужен стабильный порядок (например, результаты по исходным индексам), используй **слайс результатов с индексами**, а не канал:

```go
func parallelMap[T, R any](ctx context.Context, items []T, f func(context.Context, T) (R, error)) ([]R, error) {
    results := make([]R, len(items))
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(runtime.NumCPU())

    for i, item := range items {
        i, item := i, item
        g.Go(func() error {
            r, err := f(ctx, item)
            if err != nil {
                return err
            }
            results[i] = r // запись в свою ячейку - без гонки
            return nil
        })
    }
    return results, g.Wait()
}
```

Гонки нет, потому что каждая горутина пишет **в свою ячейку** слайса по индексу `i`.

---

## Circuit breaker: защита от падающего сервиса

Если внешний сервис упал - не долбись в него 1000 раз в секунду, подожди. Состояние "автомата":

```
  closed  >  open (много ошибок подряд)
     ↑         ↓
     ↑       half-open (пробный запрос)
     └───success (вернули в closed)
```

- **Closed**: запросы идут, считаем ошибки
- **Open**: сразу возвращаем ошибку, не трогая сервис (например, 30 сек)
- **Half-open**: пропускаем один пробный; если ок > closed, если нет > снова open

Готовая библиотека: [sony/gobreaker](https://github.com/sony/gobreaker). Концептуально это комбинация счётчика, таймера и `atomic.Value` для состояния.

---

## Bridge: канал из канала каналов

Продвинутый паттерн: у тебя есть `<-chan <-chan T` (каждый элемент - новый канал), и нужно "слить" всё в один поток `<-chan T`, уважая порядок поступления каналов.

```go
func bridge[T any](done <-chan struct{}, chanStream <-chan <-chan T) <-chan T {
    out := make(chan T)
    go func() {
        defer close(out)
        for {
            var stream <-chan T
            select {
            case s, ok := <-chanStream:
                if !ok {
                    return
                }
                stream = s
            case <-done:
                return
            }
            for v := range orDone(done, stream) {
                select {
                case out <- v:
                case <-done:
                    return
                }
            }
        }
    }()
    return out
}
```

Применение: паджинация результатов, где каждая "страница" - отдельный канал.

---

## Когда какой паттерн

| Задача | Паттерн |
|---|---|
| Обработать список параллельно с лимитом и отменой | `errgroup.WithContext` + `SetLimit` |
| Остановить цепочку обработки | `context` + `select` с `ctx.Done()` |
| Множество параллельных запросов к одному ресурсу | `singleflight.Group` |
| Ограничить частоту операций | `rate.Limiter` |
| Защититься от падающего downstream | Circuit breaker |
| Объединить N каналов в один без порядка | `merge` через WaitGroup |
| Сохранить порядок результатов | Слайс результатов с индексами |
| Каждая задача потребляет разное количество ресурсов | `semaphore.NewWeighted` |

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **Pipeline с отменой.** Почему в каждой горутине этапа нужен `select { case out <- v: case <-ctx.Done(): }`, а `for v := range in` - нет?
2. **Bounded parallelism.** Три способа ограничить количество одновременных горутин. В чём преимущество `errgroup.SetLimit` перед ручным `chan struct{}`?
3. **Singleflight.** Какую проблему решает? Что такое thundering herd? Можно ли его реализовать через `sync.Map` + `sync.WaitGroup`?
4. **Token bucket.** Что такое `burst`? Чем `rate.Wait` отличается от `rate.Allow`?
5. **`semaphore.NewWeighted`.** Когда он нужен вместо `chan struct{}`?
6. **Fan-in с порядком.** Почему `merge` через WaitGroup не гарантирует порядок? Как сохранить порядок без канала?
7. **Circuit breaker.** Три состояния. Зачем нужно состояние `half-open`?

---

## Задания

| Задача | Тема | Уровень |
|--------|------|---------|
| [03-patterns/task01](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task01) | Worker Pool с динамическим масштабированием | 🟡 |
| [03-patterns/task02](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task02) | Token Bucket Rate Limiter | 🟡 |
| [03-patterns/task03](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task03) | Pub/Sub брокер | 🔴 |
| [03-patterns/task04](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task04) | Future/Promise | 🔴 |
| [03-patterns/task05](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/03-patterns/task05) | Singleflight - дедупликация запросов | 🔴 |
| [05-hard/task03](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task03) | Actor Model | ⚫ |
| [05-hard/task04](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task04) | Connection Pool с таймаутами и health check | 🔴 |
| [05-hard/task05](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task05) | Scheduler с приоритетами и отменой | ⚫ |

---

## Полезные ссылки

- [Katherine Cox-Buday - Concurrency in Go](https://www.oreilly.com/library/view/concurrency-in-go/9781491941294/) - источник большинства паттернов
- [go.dev/blog/pipelines](https://go.dev/blog/pipelines)
- [pkg.go.dev/golang.org/x/sync/singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight)
- [pkg.go.dev/golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate)
- [sony/gobreaker](https://github.com/sony/gobreaker)
