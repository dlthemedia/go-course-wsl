# 12.1. Модель памяти Go

Модель памяти отвечает на вопрос: "когда горутина A гарантированно увидит запись, сделанную горутиной B?". Без понимания этого легко написать код с гонкой, которую не поймает `-race` детектор.

---

## Happens-before: формальное определение

Go гарантирует видимость записи только если операция записи **happens-before** операции чтения.

"Happens-before" - не про физическое время, а про гарантии синхронизации:

```go
var x int

go func() {
    x = 42          // запись
}()

fmt.Println(x)      // чтение: может увидеть 0 или 42 - нет happens-before!
```

Нет синхронизации > нет гарантий. Даже если на твоей машине всегда видно 42.

---

## Что создаёт happens-before

### Инициализация горутины

Запуск горутины через `go` happens-before начало её выполнения:

```go
x := 42
go func() {
    fmt.Println(x) // гарантированно видит 42 - go statement happens-before
}()
```

### Синхронизация через канал

Отправка в канал happens-before получения из него:

```go
ch := make(chan struct{})
x := 0

go func() {
    x = 42
    ch <- struct{}{} // отправка happens-before...
}()

<-ch               // ...получение
fmt.Println(x)    // гарантированно 42
```

Для буферизованного канала: получение N-го значения happens-before отправки (N+cap)-го. Это позволяет использовать буферизованный канал как семафор.

### sync.Mutex

`Unlock` happens-before `Lock` (следующего):

```go
var mu sync.Mutex
x := 0

go func() {
    mu.Lock()
    x = 42
    mu.Unlock() // happens-before следующего Lock
}()

mu.Lock()
fmt.Println(x) // гарантированно 42
mu.Unlock()
```

### sync.Once

`once.Do(f)` гарантирует: выполнение `f` happens-before возврата из любого `once.Do`:

```go
var once sync.Once
var config *Config

// Безопасно из любой горутины
func getConfig() *Config {
    once.Do(func() {
        config = loadConfig()
    })
    return config // гарантированно видит инициализированный config
}
```

---

## Атомарные операции

`sync/atomic` тоже синхронизирует. Если атомарная операция B наблюдает результат атомарной операции A, то всё записанное до A видно после B:

```go
var ready atomic.Bool
var data []int

go func() {
    data = []int{1, 2, 3} // записано до Store
    ready.Store(true)
}()

for !ready.Load() { runtime.Gosched() }
// Load увидел true - значит, Store уже выполнен и data видна целиком
fmt.Println(data) // [1 2 3]
```

Гарантия действует только между атомарными операциями. Если вторая горутина читает не атомарный флаг, а обычную переменную, порядок не гарантирован:

```go
var ready bool // обычная переменная
var data []int

go func() {
    data = []int{1, 2, 3}
    ready = true // запись никто не синхронизировал
}()

for !ready { runtime.Gosched() } // гонка данных: -race её найдёт
fmt.Println(data)                // может напечатать пустой срез
```

Отсюда практический вывод: атомарный флаг синхронизирует запись `data` с её чтением, только пока обе горутины обращаются к флагу через `Load`/`Store`. Несколько переменных «одним шагом» атомарные операции не меняют - для этого нужны `Mutex` или канал.

---

## Двойная проверка (double-checked locking)

Классический антипаттерн, который в Go работает правильно только с `sync.Once`:

```go
// НЕПРАВИЛЬНО: гонка данных между проверкой и записью
if instance == nil {
    mu.Lock()
    if instance == nil {
        instance = newExpensive()
    }
    mu.Unlock()
}

// ПРАВИЛЬНО
var once sync.Once
func getInstance() *Expensive {
    once.Do(func() { instance = newExpensive() })
    return instance
}
```

---

## Рабочий пример

```bash
cd example
go run -race main.go
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `12-internals/12.1-memory-model/tasks/`.

### Задание 1 - Найти скрытую гонку

В [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/blob/main/12-internals/12.1-memory-model/tasks/task01/main.go) есть гонка данных: запуск с `-race` её покажет. Найди, где нарушен happens-before, и исправь.

### Задание 2 - Семафор через канал

Реализуй `Semaphore` - примитив, ограничивающий количество одновременных операций. Используй буферизованный канал и свойства happens-before. Напиши тест с `-race`.
