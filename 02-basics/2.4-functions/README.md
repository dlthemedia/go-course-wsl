# 2.4. Функции, замыкания и defer

Функции в Go - очень гибкий инструмент. Они могут возвращать несколько значений, их можно передавать как параметры, создавать прямо внутри других функций и "запоминать" переменные из окружения.

---

## Несколько возвращаемых значений

В Go функция может вернуть сразу несколько значений. Это используется повсеместно - особенно для возврата результата и ошибки одновременно.

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("деление на ноль")
    }
    return a / b, nil
}

result, err := divide(10, 3)
if err != nil {
    fmt.Println("Ошибка:", err)
    return
}
fmt.Println(result)
```

Обрати внимание: `nil` - это "пустое" значение для ошибки. Если ошибки нет, возвращаем `nil`.

---

## Именованные результаты

Возвращаемым значениям можно дать имена прямо в сигнатуре функции. Тогда они ведут себя как обычные переменные внутри функции.

```go
func minMax(nums []int) (min, max int) {
    min, max = nums[0], nums[0]
    for _, n := range nums[1:] {
        if n < min {
            min = n
        }
        if n > max {
            max = n
        }
    }
    return // пустой return - вернёт min и max
}
```

Когда это удобно: когда имена возвращаемых значений делают код понятнее. Не злоупотребляй - в простых функциях это лишний шум.

---

## Анонимные функции и замыкания

Функцию можно создать прямо внутри другой функции, без имени, и даже сразу вызвать.

```go
square := func(x int) int {
    return x * x
}
fmt.Println(square(5)) // 25
```

**Замыкание** - это анонимная функция, которая "помнит" переменные из окружения, в котором была создана:

```go
func makeCounter() func() int {
    count := 0
    return func() int {
        count++    // count живёт в памяти, пока счётчик существует
        return count
    }
}

counter := makeCounter()
fmt.Println(counter()) // 1
fmt.Println(counter()) // 2
fmt.Println(counter()) // 3
```

Каждый раз, когда ты вызываешь `makeCounter()`, создаётся новый независимый счётчик со своей переменной `count`.

---

## Где используются замыкания на практике

**Middleware** - обёртка над функцией, добавляющая поведение до/после:

```go
func withLogging(handler func(string)) func(string) {
    return func(req string) {
        fmt.Printf("[LOG] > %s\n", req)
        handler(req)
        fmt.Printf("[LOG] ← %s готово\n", req)
    }
}

process := func(req string) { fmt.Println("обрабатываем:", req) }
logged := withLogging(process)
logged("order-42")
```

**Мемоизация** - кеш результатов дорогих вычислений:

```go
func memoize(fn func(int) int) func(int) int {
    cache := map[int]int{}
    return func(n int) int {
        if v, ok := cache[n]; ok {
            return v
        }
        result := fn(n)
        cache[n] = result
        return result
    }
}

slowSquare := func(n int) int {
    time.Sleep(100 * time.Millisecond)
    return n * n
}
fastSquare := memoize(slowSquare)
fmt.Println(fastSquare(5))  // 100ms - вычисляет
fmt.Println(fastSquare(5))  // 0ms - из кеша
```

**Ловушка в цикле** - до Go 1.22 все горутины делили одну переменную:

```go
// До Go 1.22: все горутины печатали одно и то же число,
// потому что делили одну переменную i
for i := 0; i < 3; i++ {
    go func() { fmt.Println(i) }()
}

// Go 1.22+: переменная i своя на каждой итерации,
// горутины напечатают 0, 1 и 2 в непредсказуемом порядке
for i := 0; i < 3; i++ {
    go func() { fmt.Println(i) }()
}

// Старый приём - передать значение аргументом - по-прежнему работает
for i := 0; i < 3; i++ {
    go func(n int) { fmt.Println(n) }(i)
}
```

---

## defer: "отложить до выхода из функции"

`defer` откладывает выполнение команды до момента, когда функция завершится - неважно, нормально или из-за ошибки.

```go
func readFile(name string) {
    f, err := os.Open(name)
    if err != nil {
        return
    }
    defer f.Close() // будет вызван автоматически перед выходом из readFile

    // ... работаем с файлом ...
}
```

Это гарантирует, что ресурс (файл, соединение с базой данных) всегда закроется, даже если в середине функции произойдёт ошибка.

Если несколько `defer` - они выполняются в обратном порядке (последний добавленный - первым выполняется):

```go
defer fmt.Println("третий")  // выполнится 3-м (последний вызов - первым выполняется)
defer fmt.Println("второй")  // выполнится 2-м
defer fmt.Println("первый")  // выполнится 1-м
// Порядок вывода: первый, второй, третий
```

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

### Задание 1 - Замер времени через defer

Напиши функцию `timeTrack(name string) func()`, которая:
1. Запоминает время старта
2. Возвращает функцию, которая при вызове выводит имя операции и сколько времени прошло

Использование должно выглядеть так:
```go
defer timeTrack("моя операция")()
```

Открой [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.4-functions/tasks/task01/main.go).

### Задание 2 - Счётчик с состоянием

Напиши функцию `makeCounter(start int) func() int`, которая создаёт счётчик, начинающийся с числа `start`. Каждый вызов счётчика возвращает следующее число.

Открой [`tasks/task02/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.4-functions/tasks/task02/main.go).

### Задание 3 - Мемоизация

Напиши функцию `memoize(fn func(int) int) func(int) int`, которая принимает "медленную" функцию и возвращает её кешированную версию. Повторный вызов с тем же аргументом должен возвращать результат мгновенно.

Открой [`tasks/task03/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.4-functions/tasks/task03/main.go).

Ожидаемый вывод:
```
fib(10) = 55 (вычислено за ~X мс)
fib(10) = 55 (из кеша за ~0 мс)
fib(20) = 6765 (вычислено за ~X мс)
```

Подсказка: наивный `fib(20)` - это больше 20 тысяч вызовов. Если внутри функции стоит `time.Sleep`, такой запуск идёт несколько минут; чтобы быстро проверить себя, временно возьми `fib(10)`.

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-closures](https://github.com/Go-Courses-Tasks/go-course-tasks-closures)** - углублённые задачи по замыканиям и функциям высшего порядка.

```
Что внутри:
• Фабрика умножителей
• Аккумулятор
• Почему WaitGroup передаётся параметром, а не живёт снаружи
• Декоратор - добавить поведение к функции
• Ловушка с замыканиями в горутинах
```
