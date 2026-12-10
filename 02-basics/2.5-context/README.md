# 2.5. Контекст: отмена и таймауты

Представь, что ты отправляешь запрос к базе данных, но она не отвечает уже 30 секунд. Что делать? Ждать вечно? Нет - нужно отменить операцию. Именно для этого в Go существует пакет `context`.

Контекст - это объект, который передаётся через всю цепочку вызовов функций и несёт в себе сигнал об отмене или дедлайн (крайний срок выполнения).

---

## Зачем передавать контекст первым аргументом?

В Go принято передавать контекст первым параметром во все функции, которые могут "зависнуть": запросы к базе данных, сетевые вызовы, долгие вычисления.

```go
func getUserFromDB(ctx context.Context, userID int) (User, error) {
    // функция может проверять ctx.Done() чтобы понять, нужно ли продолжать
}
```

Это не просто договорённость - многие стандартные библиотеки требуют контекст.

---

## context.WithTimeout: "выполни за N секунд или откажись"

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel() // всегда вызывай cancel, чтобы освободить ресурсы

// Теперь ctx автоматически отменится через 5 секунд
result, err := doSomethingSlow(ctx)
if err != nil {
    // если операция не успела - здесь будет context.DeadlineExceeded
}
```

Зачем `defer cancel()`: даже если операция завершилась раньше таймаута, нужно освободить внутренние ресурсы. `cancel()` делает это. Забыть его вызвать - значит создать утечку памяти.

---

## context.WithCancel: "отмени когда я скажу"

```go
ctx, cancel := context.WithCancel(context.Background())

go func() {
    time.Sleep(2 * time.Second)
    cancel() // через 2 секунды отменяем
}()

// Долгая операция завершится когда придёт сигнал отмены
err := doWork(ctx)
```

`WithCancel` даёт тебе ручное управление: ты сам решаешь, когда отменить операцию.

---

## context.WithCancel: остановить горутины снаружи

`WithCancel` - самый частый способ остановить запущенные горутины. Функция `cancel()` закрывает канал `ctx.Done()`, и все горутины, которые его слушают, завершатся.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

done := make(chan struct{})

go func() {
    defer close(done)
    for {
        select {
        case <-ctx.Done():
            fmt.Println("горутина остановлена:", ctx.Err())
            return
        default:
            fmt.Println("работаю...")
            time.Sleep(300 * time.Millisecond)
        }
    }
}()

time.Sleep(1 * time.Second)
cancel() // посылаем сигнал остановки
<-done   // ждём, пока горутина действительно завершится
```

Канал `done` нужен, чтобы `main` не закончился раньше горутины: без него программа выходит через 100 мс после `cancel()`, а горутина в это время ещё спит и строку про остановку напечатать не успевает.

Правило: **всегда вызывай `cancel()` через `defer`**, даже если отмена уже произошла - это освобождает внутренние ресурсы.

---

## context.WithValue: передача данных через слои

Иногда нужно передать значение (например, ID запроса) через много слоёв функций, не меняя их сигнатуру.

```go
// Создаём уникальный тип для ключа, чтобы не было конфликтов
type contextKey string
const requestIDKey contextKey = "request-id"

// Кладём значение в контекст
ctx := context.WithValue(context.Background(), requestIDKey, "abc-123")

// В любом месте цепочки достаём значение
func handleRequest(ctx context.Context) {
    id := ctx.Value(requestIDKey).(string)
    fmt.Println("Обрабатываем запрос:", id)
}
```

Важно: не злоупотребляй `WithValue`. Он предназначен для технических данных (идентификатор запроса, токен аутентификации), а не для передачи бизнес-логики.

### Контекст не хранят в структурах

```go
// Плохо: контекст в структуре
type Service struct {
    ctx context.Context  // ❌
}

// Хорошо: контекст передаётся в каждый метод
func (s *Service) GetUser(ctx context.Context, id int) (*User, error) { ... }
```

---

## Как функция проверяет, не отменили ли её?

Внутри долгой функции нужно периодически проверять `ctx.Done()`:

```go
func processItems(ctx context.Context, items []Item) error {
    for _, item := range items {
        select {
        case <-ctx.Done():
            return ctx.Err() // возвращаем причину отмены
        default:
            process(item) // обрабатываем следующий элемент
        }
    }
    return nil
}
```

`ctx.Done()` - это канал, который закрывается при отмене. Подробнее о каналах - в разделе 4.2.

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Полезные ссылки
- https://www.youtube.com/watch?v=2cxmJUJ2Ge0

## Задания

### Задание 1 - Таймаут запроса

Напиши функцию `fetchData(ctx context.Context) (string, error)`, которая имитирует долгий запрос (например, `time.Sleep(3 * time.Second)`). Вызови её с таймаутом в 1 секунду.

Открой [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.5-context/tasks/task01/main.go).

Ожидаемый вывод:
```
Запрос не успел: context deadline exceeded
```

### Задание 2 - Идентификатор запроса через `context.WithValue`

Передай `requestID` через цепочку функций через `context.WithValue`. Обязательно используй собственный тип-ключ (не `string`), чтобы избежать коллизий. `middleware` кладёт в контекст `req-42`, `handler` достаёт и печатает.

Открой [`tasks/task02/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.5-context/tasks/task02/main.go).

Ожидаемый вывод:
```
Обрабатываем запрос: req-42
```

### Задание 3 - Остановить воркер

Напиши функцию `worker(ctx context.Context, id int)`, которая печатает `"воркер N работает..."` каждые 500мс, пока контекст не отменён. В `main()` запусти два воркера и останови их через 2 секунды с помощью `WithCancel`.

Открой [`tasks/task03/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.5-context/tasks/task03/main.go).

Ожидаемый вывод:
```
воркер 1 работает...
воркер 2 работает...
воркер 1 работает...
воркер 2 работает...
...
воркер 1 остановлен: context canceled
воркер 2 остановлен: context canceled
```

Строк «работает...» будет три-четыре на каждого воркера: воркер печатает каждые 500 мс, а остановку делают через 2 с. Порядок строк между воркерами не гарантирован.

### Задание 4 - Контекст через три слоя

Реализуй цепочку `handler > service > repository`, где каждая функция принимает `ctx context.Context`. В `handler` положи в контекст `requestID` через `WithValue`. В `repository` достань его и напечатай. Симулируй работу через `time.Sleep`. Если контекст отменили до завершения - верни ошибку.

Открой [`tasks/task04/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.5-context/tasks/task04/main.go).

Ожидаемый вывод:
```
[req-99] получаем данные из БД...
[req-99] готово
```

---

## Как контекст течёт через слои

```mermaid
flowchart TD
    A[HTTP Request] --> B["Handler\nWithValue(requestIDKey, id)"]
    B --> C["Service\nWithTimeout(ctx, 5s)"]
    C --> D["Repository\nctx.Value(requestIDKey)\nselect { case &lt;-ctx.Done() }"]
```

> Правило: ctx - всегда первый параметр, никогда не хранить в struct

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-context](https://github.com/Go-Courses-Tasks/go-course-tasks-context)** - задачи по контексту от простых до сложных:

```
Что внутри:
• Остановка нескольких горутин одновременно
• Таймаут для медленной операции
• Передача данных через WithValue
• Контекст, горутины и WaitGroup вместе
• Дочерний контекст не отменяет родителя
```
