# 4.3. Синхронизация: Mutex, Once, ErrGroup, Pool

Каналы - не единственный способ координировать горутины. В пакете `sync` и смежном пакете `golang.org/x/sync/errgroup` есть специальные инструменты для типичных задач.

## Зачем вообще нужна синхронизация

Многие думают, что синхронизация нужна только для **атомарности** - чтобы `counter++` не "потерялся". Это важно, но только половина истории. Вторая половина - **видимость**.

Без явной синхронизации одна горутина может записать в переменную, а другая горутина **никогда не увидит** эту запись - процессор держит значение в регистре или в локальном кеше ядра, и до другого ядра запись доходит только в момент синхронизации.

```go
var ready bool
var data int

// Горутина A
data = 42
ready = true

// Горутина B (другое ядро)
for !ready { }       // может крутиться вечно - запись ready может не доходить
fmt.Println(data)    // даже если увидит ready=true, может увидеть data=0
```

Go Memory Model формально определяет "точки синхронизации" - операции, которые гарантируют, что всё, что было до, станет видно другим горутинам:

- отправка/приём из канала
- `Lock/Unlock`, `RLock/RUnlock`
- `atomic.Store`/`atomic.Load`
- `sync.Once.Do`, `sync.WaitGroup.Done`/`Wait`
- `close(ch)` > все `<-ch` после закрытия

> Отношение называется **happens-before**. Формальный разбор - в [12.1. Модель памяти Go](../../12-internals/12.1-memory-model/); источник - go.dev/ref/mem. Правило на каждый день: **любая общая переменная читается и пишется либо через канал, либо под мьютексом, либо через `atomic` - без исключений**. Всё остальное - потенциальная гонка, которую поймает или не поймает `-race`.

## Когда что выбирать

| Задача | Инструмент |
|---|---|
| Передать данные между горутинами | `channel` |
| Одна переменная: число, флаг, указатель | `sync/atomic` |
| Защитить несколько полей вместе | `sync.Mutex` |
| Много читателей, редкий писатель | `sync.RWMutex` |
| Запустить один раз (init, lazy) | `sync.Once` |
| N горутин + обработка ошибок | `errgroup` |
| Ограничить параллелизм (N = max) | `chan struct{}` семафор |
| Переиспользовать дорогие объекты | `sync.Pool` |

---

## Mutex: замок на общий ресурс

Mutex (от англ. "mutual exclusion" - взаимное исключение) - это замок. Только одна горутина может держать замок в один момент времени. Все остальные ждут.

```go
type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()         // берём замок
    defer c.mu.Unlock() // обязательно отпустим при выходе
    c.value++
}

func (c *SafeCounter) Get() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

`RWMutex` - это улучшенный вариант: несколько горутин могут читать одновременно, но писать - только одна:

```go
var mu sync.RWMutex

mu.RLock()   // несколько читателей могут держать одновременно
data := shared
mu.RUnlock()

mu.Lock()    // только один писатель
shared = data
mu.Unlock()
```

---

## sync.Once: выполнить ровно один раз

`Once` гарантирует, что функция будет выполнена ровно один раз, даже если несколько горутин вызовут её одновременно. Классический пример - инициализация соединения с базой данных.

```go
var (
    instance *Database
    once     sync.Once
)

func GetDB() *Database {
    once.Do(func() {
        instance = &Database{} // выполнится только при первом вызове
        instance.Connect()
    })
    return instance
}
```

---

## errgroup: параллельные задачи с обработкой ошибок

`errgroup` из пакета `golang.org/x/sync` - это `WaitGroup` с поддержкой ошибок. Если хотя бы одна горутина вернула ошибку, `Wait()` вернёт её.

```go
import "golang.org/x/sync/errgroup"

g := new(errgroup.Group)

g.Go(func() error {
    return fetchUserData()
})
g.Go(func() error {
    return fetchOrderData()
})

if err := g.Wait(); err != nil {
    fmt.Println("Одна из операций завершилась с ошибкой:", err)
}
```

Это удобнее, чем вручную собирать ошибки через каналы.

### errgroup.WithContext: отмена при первой ошибке

На проде почти всегда используют `errgroup.WithContext`. Если одна из горутин вернёт ошибку - **контекст автоматически отменяется**, остальные горутины могут это увидеть через `ctx.Done()` и прервать работу:

```go
g, ctx := errgroup.WithContext(ctx)

for _, url := range urls {
    url := url
    g.Go(func() error {
        req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
        resp, err := http.DefaultClient.Do(req) // отменится при ctx.Done()
        if err != nil {
            return err
        }
        defer resp.Body.Close()
        return process(resp.Body)
    })
}

if err := g.Wait(); err != nil {
    return fmt.Errorf("одна из подзадач упала: %w", err)
}
```

**Ключевой момент:** `ctx` уже передан внутрь горутин. Если одна из них упадёт - остальные запросы автоматически прервутся, а не будут тратить ресурсы.

### errgroup.SetLimit: ограничение параллелизма

`g.SetLimit(n)` ограничивает количество одновременно работающих горутин в группе - встроенный семафор, без руками-написанного `chan struct{}`:

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(10) // не более 10 одновременных закачек

for _, url := range urls {
    url := url
    g.Go(func() error { return download(ctx, url) })
}
return g.Wait()
```

---

## sync.Pool: переиспользование объектов

`Pool` - это пул объектов, которые можно брать и возвращать. Вместо того чтобы создавать новый объект каждый раз (и нагружать сборщик мусора), берёшь из пула готовый:

```go
var bufPool = sync.Pool{
    New: func() any {
        return new(bytes.Buffer) // создаётся только если пул пуст
    },
}

buf := bufPool.Get().(*bytes.Buffer) // берём из пула
buf.Reset()                          // обязательно сбрасываем состояние
defer bufPool.Put(buf)               // возвращаем в пул

buf.WriteString("данные")
```

Используй `Pool` когда: у тебя высокая нагрузка, объекты создаются часто и дорого стоят (буферы, соединения).

---

## sync/atomic: атомарные операции

`sync/atomic` - инструмент для работы с отдельными переменными без мьютекса. Операция `counter++` - это три шага: *прочитать > изменить > записать*. Если две горутины делают это одновременно, один шаг затирает другой. `atomic` делает все три шага неделимыми.

```go
import "sync/atomic"

// Современный API (Go 1.19+) - предпочтительный
var counter atomic.Int64

counter.Add(1)              // атомарное +1
counter.Store(42)           // атомарная запись
val := counter.Load()       // атомарное чтение
old := counter.Swap(99)     // записать и вернуть старое значение

// Другие типы: atomic.Bool, atomic.Pointer[T], atomic.Value
var flag atomic.Bool
flag.Store(true)
fmt.Println(flag.Load())    // true
```

### Когда atomic, а когда Mutex?

```go
// atomic - только для ОДНОЙ переменной (счётчик, флаг)
var hits atomic.Int64
hits.Add(1)

// Mutex - когда нужно защитить НЕСКОЛЬКО переменных как единое целое
var mu sync.Mutex
mu.Lock()
count++
total += amount   // оба поля должны изменяться вместе
mu.Unlock()
```

### CAS: Compare-And-Swap

`CompareAndSwap` (CAS) - атомарная операция "сравни и замени": **записывает новое значение только если текущее равно ожидаемому**. Возвращает `true` если замена произошла.

```go
var state atomic.Int64

// Установить значение 1, но только если сейчас 0
swapped := state.CompareAndSwap(0, 1)
// swapped=true  > было 0, стало 1
// swapped=false > значение уже != 0, ничего не изменилось
```

Отличие от `Add`: `Add` всегда меняет значение; `CAS` - только при совпадении. Типичное применение - реализация спин-лока или однократный переход флага (`false > true`).

### Реальное применение: метрики и флаги

```go
// Счётчик HTTP-запросов
var totalRequests atomic.Int64
func handler(w http.ResponseWriter, r *http.Request) {
    totalRequests.Add(1)
    // ...
}

// Флаг graceful shutdown
var isShuttingDown atomic.Bool
func shutdown() { isShuttingDown.Store(true) }
func process()  {
    if isShuttingDown.Load() { return }
    // работаем дальше
}
```

---

## sync.Cond: условная переменная

`sync.Cond` нужен когда горутина должна **ждать выполнения условия**, а не просто занятости мьютекса. Типичный пример - очередь: потребитель ждёт пока появятся данные, производитель сигнализирует об этом.

```go
type Queue struct {
    mu    sync.Mutex
    cond  *sync.Cond
    items []int
}

func NewQueue() *Queue {
    q := &Queue{}
    q.cond = sync.NewCond(&q.mu)
    return q
}

func (q *Queue) Push(v int) {
    q.mu.Lock()
    q.items = append(q.items, v)
    q.cond.Signal() // разбудить одного ожидающего
    q.mu.Unlock()
}

func (q *Queue) Pop() int {
    q.mu.Lock()
    defer q.mu.Unlock()
    for len(q.items) == 0 {
        q.cond.Wait() // атомарно: отпустить мьютекс + заснуть
        // после пробуждения мьютекс снова захвачен
        // цикл for - обязателен: пока мьютекс был отпущен, элемент уже могли забрать
    }
    v := q.items[0]
    q.items = q.items[1:]
    return v
}
```

- `Signal()` - разбудить **одну** ожидающую горутину
- `Broadcast()` - разбудить **все** ожидающие горутины
- `Wait()` внутри `for` - обязательно. В Go `Wait` не возвращается без `Signal` или `Broadcast`, но во время ожидания мьютекс отпущен, и условие может снова стать ложным: после `Broadcast` элемент достанется только одной из разбуженных горутин. После пробуждения условие нужно проверить заново

Когда использовать `sync.Cond` вместо канала: когда нужно уведомить несколько горутин об изменении состояния (`Broadcast`) и когда нет данных для передачи, только сигнал.

---

## sync.Map: потокобезопасная карта

Стандартный `map` не безопасен для конкурентного доступа. `sync.Map` - специальная реализация, оптимизированная для двух сценариев:
1. Ключ записывается один раз, читается много раз
2. Разные горутины работают с разными ключами (без пересечений)

```go
var m sync.Map

// Store: запись
m.Store("user:42", &User{Name: "Аня"})

// Load: чтение
val, ok := m.Load("user:42")
if ok {
    user := val.(*User)
    fmt.Println(user.Name)
}

// LoadOrStore: атомарно загрузить или сохранить
actual, loaded := m.LoadOrStore("user:42", &User{Name: "Коля"})
// loaded=true > вернул существующего, loaded=false > сохранил нового

// Delete: удаление
m.Delete("user:42")

// Range: перебор (порядок не определён)
m.Range(func(key, value any) bool {
    fmt.Println(key, value)
    return true // false = остановить перебор
})
```

**Когда НЕ использовать `sync.Map`:** если нужно часто обновлять существующие ключи - обычный `map` + `sync.RWMutex` будет быстрее.

### map + RWMutex vs sync.Map: когда что

| Сценарий | Что выбрать |
|---|---|
| Ключ записывается один раз, потом только читается | `sync.Map` |
| Разные горутины работают с разными ключами (hot-shard) | `sync.Map` |
| Активные обновления существующих ключей | `map` + `sync.RWMutex` |
| Нужен итератор / `len()` / юнион операций | `map` + `sync.RWMutex` |
| Статичный набор ключей (например, registry по handler’ам) | `sync.Map` |

> В общем случае по умолчанию бери `map` + `sync.RWMutex` - это предсказуемо, понятно, типизировано. `sync.Map` - только когда есть явный профилировочный довод.

---

## RWMutex: диаграмма состояний

```mermaid
stateDiagram-v2
    [*] --> Unlocked
    Unlocked --> ReadLocked : RLock() - несколько одновременно
    ReadLocked --> Unlocked : все RUnlock()
    Unlocked --> WriteLocked : Lock() - только один
    WriteLocked --> Unlocked : Unlock()
    note right of ReadLocked
        разделяемый доступ
    end note
    note right of WriteLocked
        эксклюзивный доступ
    end note
```

## Паттерн: Семафор через канал

Когда нужно ограничить количество одновременных горутин (например, max 5 параллельных HTTP-запросов):

```go
sem := make(chan struct{}, 5) // максимум 5 "слотов"

for _, url := range urls {
    sem <- struct{}{}          // занять слот (ждём если все заняты)
    go func(u string) {
        defer func() { <-sem }() // освободить слот
        fetch(u)
    }(url)
}
```

```
sem = make(chan struct{}, 5):
  ┌───┬───┬───┬───┬───┐
  │ • │ • │ • │   │   │  ← 3 заняты, 2 свободны
  └───┴───┴───┴───┴───┘
  горутина 6 ждёт пока не освободится слот
```

## Четыре вида дедлока: как отличить

Это ровно те 4 сценария, с которыми работает задача [05-hard/task02](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task02):

```
1. Circular wait (самый частый)
   G1 держит mu1, ждёт mu2
   G2 держит mu2, ждёт mu1
   > Решение: всегда захватывай мьютексы в одном порядке

2. Goroutine + unbuffered channel без получателя
   ch := make(chan int)
   ch <- 42  // блокируется навсегда - никто не читает
   > Решение: буферизованный канал или сначала запусти горутину-получателя.
     Вариант "select с default" отбросит сообщение - подходит, только если это приемлемо.

3. Рекурсивный Lock (sync.Mutex НЕ рекурсивный)
   func (c *T) Outer() { c.mu.Lock(); defer c.mu.Unlock(); c.Inner() }
   func (c *T) Inner() { c.mu.Lock(); ... }  // ← дедлок: та же горутина
   > Решение: вынеси незаблокированную версию (doInner без Lock) и вызывай её

4. WaitGroup.Add после go func()
   go func() { wg.Add(1); defer wg.Done(); ... }()
   wg.Wait()  // может завершиться до Add > гонка/ранний выход
   > Решение: всегда wg.Add(1) ДО оператора go
```

> На собесах дополнительно спрашивают про **Lock + channel wait** (горутина держит мьютекс и ждёт из канала, а писатель в канал пытается взять тот же мьютекс). Правило: **никогда не держи мьютекс во время блокирующей операции с каналом**.

## Задания

### Задание 1 - Безопасный счётчик

В [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/04-concurrency/4.3-sync/tasks/task01/main.go) создай структуру `SafeCounter` с полем `sync.Mutex` и методами `Increment()` и `Value() int`. Запусти 1000 горутин, каждая вызывает `Increment()`.

Проверь: `go run -race main.go` не должен выдавать предупреждений. Ожидаемый вывод: `Финальный счётчик: 1000`.

### Задание 2 - Параллельные запросы с errgroup

У тебя есть список из 3 сервисов. Обратись ко всем параллельно через `errgroup`. Один из сервисов намеренно нерабочий - проверь что ошибка правильно возвращается.

Открой [`tasks/task02/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/04-concurrency/4.3-sync/tasks/task02/main.go).

Ожидаемый вывод (порядок строк "Опрашиваем:" может быть любым):
```
Опрашиваем: users
Опрашиваем: products
Опрашиваем: broken-service
Ошибка: сервис 'broken-service' недоступен
```

### Задание 3 - Atomic счётчик

В [`tasks/task03/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/04-concurrency/4.3-sync/tasks/task03/main.go) реализуй **оба** счётчика - `MutexCounter` через `sync.Mutex` и `AtomicCounter` через `atomic.Int64` - и запусти 1000 горутин на каждый. Проверь с флагом `-race`.

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **Mutex vs RWMutex vs atomic.** Когда что использовать? Приведи пример для каждого.
2. **Дедлок.** Опиши четыре вида дедлока из раздела "Четыре вида дедлока". Как каждый исправить? Что такое "Lock + channel wait" и почему нельзя держать мьютекс во время блокирующей операции с каналом?
3. **sync.Once.** Почему нельзя просто сделать `if instance == nil`? Как `sync.Once` защищает от гонки инициализации?
4. **errgroup.** Чем `errgroup` удобнее `WaitGroup` + канал ошибок? Как работает отмена через `errgroup.WithContext`?
5. **map + RWMutex vs sync.Map.** Когда выбрать один, а когда другой? Почему нельзя читать map из нескольких горутин без защиты?
6. **Семафор.** Как ограничить количество одновременно работающих горутин? Напиши семафор на канале ручами.
7. **sync.Pool.** Что такое `sync.Pool` и в каких случаях он помогает производительности? Почему обязательно вызывать `Reset()` до использования?
8. **sync.Cond.** Когда использовать `sync.Cond` вместо канала? Почему `Wait()` всегда должен быть внутри `for`, а не `if`?
9. **CAS (Compare-And-Swap).** Что делает `counter.CompareAndSwap(old, new)`? Приведи пример где это полезно. Чем он отличается от `counter.Add(1)`?
10. **Memory model.** Зачем нужна синхронизация, если в коде нет гонки записи (например, флаг `ready`)? Какие операции в Go создают happens-before?
11. **errgroup.WithContext.** Чем он лучше `new(errgroup.Group)`? Что происходит с остальными горутинами, когда одна вернула ошибку?
12. **errgroup.SetLimit.** Как ограничить параллелизм без ручного семафора?

---

## 🏋️ Продвинутые задачи

**[go-course-tasks-concurrency](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency)** - задачи по синхронизации и дедлокам:

| Задача | Тема | Уровень |
|--------|------|---------|
| [02-sync/task01](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/02-sync/task01) | RWMutex TTL-кеш | 🟡 |
| [02-sync/task02](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/02-sync/task02) | sync.Once - ленивая инициализация | 🟢 |
| [02-sync/task03](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/02-sync/task03) | Семафор Acquire/Release | 🟡 |
| [02-sync/task04](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/02-sync/task04) | Барьер: все горутины ждут друг друга | 🔴 |
| [02-sync/task05](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/02-sync/task05) | sync.Cond - очередь с ожиданием | 🔴 |
| [04-classic/task01](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/04-classic/task01) | Dining Philosophers - без дедлока | 🔴 |
| [05-hard/task01](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task01) | Concurrent Map с шардированием | 🔴 |
| [05-hard/task02](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task02) | Deadlock Detector - 4 сценария | 🔴 |
| [05-hard/task06](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency/tree/main/05-hard/task06) | Потокобезопасный LRU-кеш | 🔴 |

> Rate Limiter, Singleflight и Worker Pool относятся к "паттернам" и собраны в [4.6](../4.6-patterns/).
