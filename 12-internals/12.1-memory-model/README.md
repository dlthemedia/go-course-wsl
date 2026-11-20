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

`sync/atomic` обеспечивает happens-before только если операции согласованы:

```go
var ready atomic.Bool

go func() {
    setupData()    // НЕ гарантированно happens-before чтения x!
    ready.Store(true)
}()

for !ready.Load() { runtime.Gosched() }
// ready.Load() вернуло true, но setupData() могла не завершиться
// для настоящей синхронизации нужен Mutex или канал
```

Атомарные операции гарантируют только атомарность самой операции над одной переменной, но не порядок других операций вокруг неё.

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

### Задание 1 - Найти скрытую гонку

В `tasks/task01/main.go` есть код без явных гонок (детектор `-race` не находит). Но поведение непредсказуемо. Найди нарушение happens-before и исправь.

### Задание 2 - Семафор через канал

Реализуй `Semaphore` - примитив, ограничивающий количество одновременных операций. Используй буферизованный канал и свойства happens-before. Напиши тест с `-race`.
