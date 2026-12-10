# 4.7. Тестирование конкурентного кода

Тесты на конкурентный код - отдельная дисциплина. Обычные ассерты и `time.Sleep` тут не работают: сегодня тест зелёный, завтра - флапает в CI. Этот раздел собирает приёмы, которые делают такие тесты **детерминированными** и **ловят реальные баги**.

---

## Правило №1: всегда с `-race`

Детектор гонок - самая сильная страховка. Он замедляет тесты в 2–10 раз, но ловит целый класс багов, которые иначе всплывут только в продакшене.

```bash
go test -race ./...
go test -race -count=10 ./...   # прогнать 10 раз, чтобы поймать редкие гонки
```

В CI пайплайне `-race` должен быть **обязательным** для всех тестов. Обычно делают два шага: быстрый прогон без `-race` для фидбэка, и полный с `-race` - как gate для мёржа.

### Пример гонки, которую ловит только -race

```go
func TestCounter(t *testing.T) {
    var c int
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() { defer wg.Done(); c++ }()
    }
    wg.Wait()
    if c != 100 {
        t.Errorf("got %d, want 100", c)
    }
}
```

Иногда тест проходит (случайно получилось 100), иногда падает. С `-race` сразу видим `WARNING: DATA RACE`.

---

## `t.Parallel()`: ускорить и поймать зависимости

Тесты в одном пакете по умолчанию выполняются **последовательно**. `t.Parallel()` помечает тест как параллелизуемый - Go запустит его одновременно с другими параллельными тестами:

```go
func TestFoo(t *testing.T) {
    t.Parallel()
    // ...
}
```

Польза двойная:

1. **Скорость.** Медленные I/O-тесты могут выполняться параллельно.
2. **Отлов скрытых зависимостей.** Если тесты шарят глобальное состояние (файлы, переменные, БД без изоляции) - параллельный прогон их поймает.

### Ловушка параллельных табличных тестов (до Go 1.22)

```go
// ❌ До Go 1.22: все параллельные subtests увидят последний tc
for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
        t.Parallel()
        check(tc.input) // tc - переменная цикла!
    })
}

// ✅ Fix до 1.22: копия
for _, tc := range cases {
    tc := tc
    t.Run(tc.name, func(t *testing.T) {
        t.Parallel()
        check(tc.input)
    })
}
```

С Go 1.22 переменная цикла создаётся каждую итерацию - копия уже не нужна. Но на собесе эту ловушку спрашивают.

---

## `goleak`: проверить, что горутины завершились

Пакет `go.uber.org/goleak` сравнивает снэпшот горутин до и после теста. Если в конце живёт горутина, которой быть не должно - тест падает с полным стектрейсом.

### Глобально для всего пакета

```go
package mypkg

import (
    "testing"
    "go.uber.org/goleak"
)

func TestMain(m *testing.M) {
    goleak.VerifyTestMain(m)
}
```

Теперь **любой** тест пакета, оставивший живую горутину, упадёт с детализацией.

### Для конкретного теста

```go
func TestWorker(t *testing.T) {
    defer goleak.VerifyNone(t)
    // ...
}
```

### Игнорирование легитимных фоновых горутин

Некоторые фреймворки (gRPC, OpenTelemetry) запускают системные горутины, которые живут всё время процесса. Их можно явно исключить:

```go
goleak.VerifyTestMain(m,
    goleak.IgnoreTopFunction("github.com/example/pkg.Run"),
    goleak.IgnoreAnyFunction("go.opencensus.io/stats/view.(*worker).start"),
)
```

---

## Не используй `time.Sleep` для синхронизации

Главный антипаттерн в concurrent-тестах: "подожду 100мс и проверю". Это:

1. **Медленно** - тесты накапливают секунды на ровном месте.
2. **Флапает** - на нагруженном CI 100мс не хватит, тест упадёт.
3. **Скрывает баги** - если в тестовой среде работает, а в проде нет, никто не заметит.

### Плохо

```go
func TestAsyncUpdate(t *testing.T) {
    service.UpdateAsync()
    time.Sleep(100 * time.Millisecond) // ← сколько? почему именно столько?
    if service.State() != "updated" {
        t.Fatal("state not updated")
    }
}
```

### Хорошо: сигнализируй через канал

```go
func TestAsyncUpdate(t *testing.T) {
    done := make(chan struct{})
    service := NewService(func() { close(done) }) // колбэк вызывается после апдейта
    service.UpdateAsync()

    select {
    case <-done:
        // ок, обновилось
    case <-time.After(time.Second):
        t.Fatal("timeout waiting for update")
    }
    if service.State() != "updated" {
        t.Fatal("state not updated")
    }
}
```

`time.After(time.Second)` - **не** замена `time.Sleep`. Это верхняя граница на случай бага, обычный путь - `<-done` сразу при готовности.

### Хорошо: `Eventually`

Если код не предоставляет точку синхронизации - поллинг с коротким шагом:

```go
func eventually(t *testing.T, cond func() bool) {
    t.Helper()
    deadline := time.Now().Add(time.Second)
    for time.Now().Before(deadline) {
        if cond() {
            return
        }
        time.Sleep(5 * time.Millisecond)
    }
    t.Fatal("condition never became true")
}
```

Используется как `eventually(t, func() bool { return service.State() == "updated" })`. В готовом виде есть в [`testify/assert.Eventually`](https://pkg.go.dev/github.com/stretchr/testify/assert#Eventually).

---

## Инъекция "часов" (clock)

Код, зависящий от `time.Now()`, `time.After` или `time.Ticker`, сложно тестировать детерминированно. Решение - пропустить время через интерфейс:

```go
type Clock interface {
    Now() time.Time
    After(time.Duration) <-chan time.Time
}

type realClock struct{}
func (realClock) Now() time.Time                       { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

type Service struct {
    clock Clock
    // ...
}
```

В тестах подставляем "фейковые часы", время в которых двигают вручную:

```go
fake := clockwork.NewFakeClock()
svc := &Service{clock: fake}

go svc.Run()
fake.Advance(10 * time.Minute) // "прошло" 10 минут, сработают все таймеры
```

Готовая библиотека: [`github.com/jonboulle/clockwork`](https://github.com/jonboulle/clockwork) или [`benbjohnson/clock`](https://github.com/benbjohnson/clock).

---

## `testing/synctest` (Go 1.25+)

Пакет stdlib для детерминированного тестирования конкурентного кода **с виртуальным временем**. Нужен Go 1.25+, и в `go.mod` модуля лучше указать `go 1.25` или новее: с `go 1.23` Go 1.27 не соберёт тест и напишет `synctest.Test requires go1.25 or later (module is go1.23)`. В Go 1.24 пакет был экспериментальным: включался через `GOEXPERIMENT=synctest` и имел другой API.

```go
package mypkg

import (
    "context"
    "fmt"
    "testing"
    "testing/synctest"
    "time"
)

func TestTimeout(t *testing.T) {
    synctest.Test(t, func(t *testing.T) {
        start := time.Now()
        ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
        defer cancel()

        done := make(chan struct{})
        go func() {
            defer close(done)
            <-ctx.Done() // ждём, пока контекст истечёт
        }()

        synctest.Wait() // дождаться, пока горутина заблокируется; время ещё не идёт

        select {
        case <-done:
            t.Fatal("контекст отменился раньше часа")
        default:
        }

        <-done // блокируемся сами: теперь заблокированы все, и часы прыгают на час вперёд

        fmt.Println(time.Since(start)) // 1h0m0s - и всё это мгновенно
    })
}
```

Суть: `synctest.Test` запускает функцию в изолированном "пузыре" со своими виртуальными часами. Пока хотя бы одна горутина пузыря может работать, время стоит. Как только блокируются все, часы мгновенно перепрыгивают к ближайшему таймеру или дедлайну. Отсюда два правила:

- `synctest.Wait()` время не двигает: он только ждёт, пока остальные горутины пузыря заблокируются, и возвращает управление.
- Чтобы время пошло, должна заблокироваться и сама горутина теста - в примере это `<-done`.

Актуально для тестов с таймерами, тикерами, `context.WithTimeout`. Каналы и другие примитивы создавай внутри функции, переданной в `synctest.Test`: ожидание объекта, созданного снаружи, пузырь не считает блокировкой, и виртуальное время не пойдёт.

---

## Стресс-тест через `-count` и `-shuffle`

Чтобы поймать редкие гонки, прогоняй тесты многократно:

```bash
go test -race -count=100 -run TestRace ./pkg     # 100 раз один тест
go test -race -shuffle=on ./...                  # рандомный порядок тестов
go test -race -timeout=30s -cpu=1,2,4,8 ./...    # разные значения GOMAXPROCS
```

`-cpu=1` особенно полезно: отключает параллелизм на уровне ядер - некоторые гонки ловятся только при переключении на одном ядре.

---

## `testing.T.Cleanup`

Альтернатива `defer` для аккуратной очистки ресурсов теста. В отличие от `defer`, работает **между подтестами**:

```go
func TestServer(t *testing.T) {
    srv := startServer(t)
    t.Cleanup(func() { srv.Close() }) // вызовется после теста

    t.Run("subtest", func(t *testing.T) {
        // srv ещё жив
    })
}
```

Хорошо сочетается с параллельными тестами: очистка идёт в правильном порядке.

---

## Проверка паник и дедлоков

### Timeout всей go-test сессии

```bash
go test -timeout 30s ./...
```

Если какой-то тест забыл отменить горутину и повис - вся сессия упадёт по таймауту, покажет стектрейсы всех горутин. Это хорошая страховка против дедлоков.

### Ручной дамп горутин при зависании

```go
func TestWithDump(t *testing.T) {
    t.Cleanup(func() {
        if t.Failed() {
            buf := make([]byte, 1<<20)
            n := runtime.Stack(buf, true)
            t.Logf("goroutine dump:\n%s", buf[:n])
        }
    })
    // ...
}
```

---

## Типовой шаблон теста на worker pool

Собираем всё вместе:

```go
func TestWorkerPool(t *testing.T) {
    t.Parallel()
    defer goleak.VerifyNone(t)

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    pool := NewPool(4)
    t.Cleanup(pool.Stop)

    const N = 100
    results := make(chan int, N)
    for i := 0; i < N; i++ {
        i := i
        pool.Submit(func() { results <- i * i })
    }

    got := make(map[int]bool)
    for i := 0; i < N; i++ {
        select {
        case v := <-results:
            got[v] = true
        case <-ctx.Done():
            t.Fatalf("timeout: получили %d/%d", len(got), N)
        }
    }
    if len(got) != N {
        t.Errorf("дубли или потери: %d уникальных из %d", len(got), N)
    }
}
```

Что проверяем:
- **Корректность** - все 100 уникальных результатов.
- **Гонки** - `-race` в CI.
- **Утечки** - `goleak.VerifyNone`.
- **Гарантия прогресса** - `ctx.WithTimeout`, не зависнем.
- **Изоляция** - `t.Parallel` показывает, что тест не опирается на глобальное состояние.
- **Чистка** - `t.Cleanup(pool.Stop)`.

---

## Benchmarks для конкурентного кода

```go
func BenchmarkMap(b *testing.B) {
    var m sync.Map
    b.RunParallel(func(pb *testing.PB) {
        i := 0
        for pb.Next() {
            m.Store(i, i)
            i++
        }
    })
}
```

`b.RunParallel` запускает N горутин (по умолчанию `GOMAXPROCS`). Полезно для сравнения `sync.Map` vs `map+RWMutex`, разных реализаций семафора и т.д.

Запуск:
```bash
go test -bench=. -benchmem -race    # с детектором гонок
go test -bench=. -cpu=1,2,4,8       # масштабирование по ядрам
```

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **`-race` в CI.** Почему без него нельзя? Какой класс багов он ловит?
2. **`t.Parallel`.** Что делает? Какая ловушка была до Go 1.22 в табличных subtests?
3. **`goleak`.** Что проверяет? Чем лучше ручного `runtime.NumGoroutine` в тесте?
4. **`time.Sleep` в тесте.** Три причины, почему это плохо. Чем заменить?
5. **Инъекция Clock.** Зачем? Покажи минимальный интерфейс.
6. **`testing/synctest`.** Какую проблему решает? В какой версии Go появился?
7. **`-count=100`.** Какие баги ловит многократный прогон?
8. **Шаблон worker-pool теста.** Какие шесть аспектов он проверяет: корректность, гонки, утечки, гарантия прогресса, изоляция, чистка?

---

## Полезные ссылки

- [pkg.go.dev/go.uber.org/goleak](https://pkg.go.dev/go.uber.org/goleak)
- [pkg.go.dev/testing/synctest](https://pkg.go.dev/testing/synctest) - виртуальное время в тестах (Go 1.24+)
- [github.com/jonboulle/clockwork](https://github.com/jonboulle/clockwork) - Clock для DI
- [The Go Blog - testing in parallel](https://go.dev/blog/subtests)
