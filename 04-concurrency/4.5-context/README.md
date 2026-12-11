# 4.5. Context в конкурентном коде

> **База уже пройдена в [2.5. Контекст](../../02-basics/2.5-context/).** Там разобраны `WithCancel`, `WithTimeout`, `WithValue`, правило "ctx первым параметром", "не клади в struct". Если это для тебя пока новое - сначала вернись в 2.5.

Здесь углубляем тему под задачи concurrency: `WithDeadline`, различие `ctx.Err()`, правильное прокидывание контекста через цепочку горутин, integration с `errgroup`, типичные ошибки в библиотечном коде.

---

## Что добавляется по сравнению с 2.6

| Тема | Где |
|---|---|
| `WithCancel`, `WithTimeout`, `WithValue`, "не в struct" | [2.6](../../02-basics/2.5-context/) |
| `WithDeadline` (конкретное время, не длительность) | здесь |
| `context.TODO()` vs `Background()` | здесь |
| `ctx.Err()`: `Canceled` vs `DeadlineExceeded` | здесь |
| Отмена цепочки горутин и распространение сигнала | здесь |
| `errgroup.WithContext` (коротко; подробно - в [4.3](../4.3-sync/#errgroupwithcontext-отмена-при-первой-ошибке)) | здесь |
| Production-паттерн "fan-out с отменой" | здесь |

---

## Background vs TODO

`context.Background()` - корень дерева. Используй в `main`, в тестах, при запуске HTTP-сервера, при старте cron-job.

`context.TODO()` - "я ещё не знаю, откуда взять настоящий контекст". Визуально отличается, линтеры (`staticcheck`, `revive`) умеют его подсвечивать как "доработать". На ревью - сигнал: пробросить `ctx` снаружи, но пока не успели.

Функционально они идентичны: оба не отменяются и не имеют таймаута.

---

## WithDeadline: абсолютное время

```go
deadline := time.Now().Add(30 * time.Second)
ctx, cancel := context.WithDeadline(parent, deadline)
defer cancel()
```

Отличие от `WithTimeout`: передаёшь конкретный момент, а не длительность. Полезно когда дедлайн приходит извне:

- HTTP-заголовок `X-Deadline`
- gRPC-метаданные с deadline
- очередь задач, где у каждой задачи свой дедлайн

> `WithTimeout(parent, d)` - это просто синтаксический сахар для `WithDeadline(parent, time.Now().Add(d))`.

---

## ctx.Err(): почему именно отменился

После `<-ctx.Done()` читаем причину через `ctx.Err()`:

| Значение | Когда |
|---|---|
| `context.Canceled` | Кто-то вызвал `cancel()` |
| `context.DeadlineExceeded` | Истёк таймаут или дедлайн |
| `nil` | Контекст ещё не отменён |

Почему это важно на проде:

```go
if err := doWork(ctx); err != nil {
    switch {
    case errors.Is(err, context.Canceled):
        // клиент закрыл соединение - это нормально, не шлём в Sentry
    case errors.Is(err, context.DeadlineExceeded):
        // SLA просадка - отправляем метрику timeouts_total
        metrics.Timeouts.Inc()
    default:
        log.Error(err)
    }
}
```

На собесе часто спрашивают: *"Как отличить отмену клиентом от истёкшего таймаута?"* - ответ здесь.

---

## Распространение отмены по цепочке горутин

Главное правило: **ctx всегда пробрасывается вглубь**. Если функция запускает горутину - передай ей ctx. Если горутина делает блокирующий вызов - он должен принимать ctx.

```mermaid
flowchart TB
    BG["context.Background()"]
    BG --> C1["WithTimeout 5s"]
    C1 --> F["fetchAll(ctx)"]
    F --> G1["g1 := fetchOne(ctx, url1)"]
    F --> G2["g2 := fetchOne(ctx, url2)"]
    G1 --> H1["http.NewRequestWithContext(ctx)"]
    G2 --> H2["http.NewRequestWithContext(ctx)"]
```

Когда сработает таймаут `C1` - отмена распространится **вниз по всему дереву**. Горутины `g1`, `g2` увидят `<-ctx.Done()`, HTTP-запросы прервутся через `NewRequestWithContext`.

### Типичная ошибка: ctx обрубили посередине

```go
// ❌ Плохо: ctx пробросили в функцию, но внутри запустили работу с Background
func (s *Service) ExpensiveOp(ctx context.Context) error {
    go func() {
        // отдельная горутина НЕ увидит отмены ctx!
        longJob(context.Background())
    }()
    return nil
}

// ✅ Хорошо: горутина принимает тот же ctx
func (s *Service) ExpensiveOp(ctx context.Context) error {
    go longJob(ctx)
    return nil
}
```

Ещё вариант - когда fire-and-forget горутина должна **пережить** вызывающий контекст (например, отправка метрики): тогда явно `context.WithoutCancel(ctx)` (Go 1.21+) или `context.Background()`, но это осознанное решение, не случайность.

---

## Long loop без I/O: проверяй ctx вручную

Если цикл долгий, но внутри нет блокирующих вызовов с ctx - `<-ctx.Done()` в `select` не сработает. Проверяй вручную:

```go
for _, item := range manyItems {
    if err := ctx.Err(); err != nil {
        return err // выходим как только контекст отменён
    }
    processCPUBound(item)
}
```

`ctx.Err()` дешёвая (внутри обычное чтение под мьютексом) - можно вызывать на каждой итерации без деградации.

---

## errgroup + context: production-паттерн

Самое частое сочетание в production-коде. Короткая версия:

```go
func fetchAll(ctx context.Context, urls []string) ([]Result, error) {
    g, ctx := errgroup.WithContext(ctx) // ← ctx теперь отменяется при первой ошибке
    g.SetLimit(10)                       // ← не более 10 одновременно
    results := make([]Result, len(urls))

    for i, url := range urls {
        i, url := i, url
        g.Go(func() error {
            res, err := fetchOne(ctx, url)
            if err != nil {
                return err // остальные fetchOne увидят ctx.Done() и прервутся
            }
            results[i] = res
            return nil
        })
    }
    return results, g.Wait()
}
```

Что здесь важного:
1. `errgroup.WithContext` **возвращает новый ctx** - его и передают в g.Go. Не используй внешний ctx.
2. `SetLimit(10)` - встроенный семафор, не пиши свой `chan struct{}`.
3. Запись в `results[i]` по индексу - без гонки, каждая горутина пишет в свою ячейку.
4. При первой ошибке `ctx` автоматически отменяется - остальные `fetchOne(ctx, ...)` прерываются.

Подробный разбор `errgroup.WithContext` и `SetLimit` - в [4.3](../4.3-sync/#errgroupwithcontext-отмена-при-первой-ошибке).

---

## Ошибки, которых нет в 2.6

**1. `context.Background()` в библиотеке.** Библиотечная функция не должна сама решать, какой у неё контекст.

```go
// ❌ Плохо: пользователь не может отменить этот запрос
func (c *Client) Fetch(url string) ([]byte, error) {
    req, _ := http.NewRequestWithContext(context.Background(), "GET", url, nil)
    ...
}

// ✅ Хорошо
func (c *Client) Fetch(ctx context.Context, url string) ([]byte, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    ...
}
```

**2. Проглоченный ctx в горутине.** Пробрасываем ctx в функцию, но горутина внутри использует `Background`. Разобрано выше.

**3. Fire-and-forget без явного решения.** Запустили горутину, которая должна пережить запрос (например, отправка события в Kafka) - но передали ей `r.Context()` из HTTP-запроса. При закрытии соединения горутина умрёт, событие потеряется. Либо используй `context.WithoutCancel(r.Context())` (Go 1.21+), либо запусти отдельный background worker с собственным ctx.

**4. Не очищенный таймер `WithTimeout` при раннем успехе.**
```go
ctx, cancel := context.WithTimeout(parent, 30*time.Second)
// defer cancel() забыли
result := fastFunc() // вернулось за 10 мс
return result // таймер живёт ещё 30 секунд - утечка
```

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **Background vs TODO.** В чём разница? Когда использовать каждый?
2. **WithTimeout vs WithDeadline.** Когда выбрать что? Как одно выразить через другое?
3. **ctx.Err().** Как отличить отмену от таймаута? Зачем это различать в логах и метриках?
4. **Распространение отмены.** Что произойдёт с дочерними контекстами при отмене родителя? А если отменить одного из потомков?
5. **Long loop без I/O.** Как правильно проверить контекст в CPU-bound цикле, где нет блокирующих вызовов?
6. **errgroup.WithContext.** Что за новый `ctx` он возвращает? Почему нельзя использовать исходный?
7. **fire-and-forget.** Когда горутина должна пережить исходный запрос, что делать с контекстом?

---

## Задания

| Задача | Тема | Уровень |
|--------|------|---------|
| [01-channels/task03](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/01-channels/task03) | Done Channel > каскадная отмена цепочки | 🟡 |
| [01-channels/task04](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/01-channels/task04) | Timeout & Select - первый ответ выигрывает | 🟡 |

Кроме того, **в каждой задаче** из [go-course-tasks-concurrency](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency) уровня 🟡 и выше - проверяй, чтобы `ctx` пробрасывался корректно во все горутины.

Задачник по чистому context: [go-course-tasks-context](https://github.com/Go-Courses-Tasks/go-course-tasks-context).

---

## Полезные ссылки

- [pkg.go.dev/context](https://pkg.go.dev/context)
- [go.dev/blog/context](https://go.dev/blog/context) - оригинальная статья команды Go
- [go.dev/blog/pipelines](https://go.dev/blog/pipelines) - pipeline с `context`
- `context.WithoutCancel` (Go 1.21+) - отсоединить от родительской отмены
- `context.Cause` (Go 1.20+) - получить исходную ошибку, которая вызвала отмену
