# 9.1. Бенчмарки: измеряем скорость кода

Прежде чем оптимизировать - нужно измерить. Бенчмарк - это тест, который запускает функцию тысячи раз и считает среднее время выполнения и количество аллокаций.

---

## Как писать бенчмарки

Файл называется `*_test.go`, функция начинается с `Benchmark`:

```go
func BenchmarkConcat(b *testing.B) {
    for i := 0; i < b.N; i++ {
        result := ""
        for j := 0; j < 100; j++ {
            result += "x" // создаёт новую строку каждый раз
        }
        _ = result
    }
}

func BenchmarkBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        var sb strings.Builder
        for j := 0; j < 100; j++ {
            sb.WriteByte('x') // пишет в буфер, без лишних аллокаций
        }
        _ = sb.String()
    }
}
```

`b.N` - это число итераций, Go подбирает его автоматически чтобы тест шёл не менее секунды.

Начиная с Go 1.24 есть `b.Loop()`: он сам подбирает число итераций и не даёт компилятору вынести тело цикла за скобки или выбросить его результат.

```go
func BenchmarkBuilder(b *testing.B) {
    for b.Loop() { // вместо for i := 0; i < b.N; i++
        // ...
    }
}
```

`b.Loop()` требует, чтобы в `go.mod` модуля было записано `go 1.24` или новее. С `go 1.23` актуальные версии Go откажутся собирать: `testing.(*B).Loop requires go1.24 or later (module is go1.23)`. В шаблонах заданий бенчмарки написаны с `b.Loop()` - работай с ними в отдельном модуле, где в `go.mod` стоит `go 1.24` или новее, либо замени цикл на `for i := 0; i < b.N; i++`.

---

## Запуск бенчмарков

```bash
go test -bench=. ./...                  # все бенчмарки
go test -bench=BenchmarkConcat ./...    # конкретный бенчмарк
go test -bench=. -benchmem ./...        # + статистика аллокаций
go test -bench=. -count=5 ./...         # запустить 5 раз для стабильности
```

Пример вывода:
```
BenchmarkConcat-8     600000     1890 ns/op    5664 B/op    99 allocs/op
BenchmarkBuilder-8   5000000      217 ns/op     248 B/op     5 allocs/op
```

Время на твоей машине будет другим, а `B/op` и `allocs/op` должны совпасть.

- `ns/op` - наносекунд на вызов
- `B/op` - байт выделено в heap на вызов
- `allocs/op` - количество обращений к аллокатору

В примере: `Builder` быстрее примерно в 9 раз и делает в 20 раз меньше аллокаций (5 против 99).

---

## Сравнение результатов: benchstat

Встроенного инструмента сравнения нет, но есть `benchstat`:

```bash
go install golang.org/x/perf/cmd/benchstat@latest

go test -bench=. -count=5 ./... > before.txt
# ... вносишь изменения ...
go test -bench=. -count=5 ./... > after.txt

benchstat before.txt after.txt
```

Вывод покажет изменение в % с доверительным интервалом - не придётся угадывать "стало лучше или хуже".

---

## Подготовка данных в бенчмарке

Если нужно подготовить данные перед измерением - используй `b.ResetTimer()`:

```go
func BenchmarkSearch(b *testing.B) {
    data := generateLargeSlice() // дорогая подготовка
    b.ResetTimer()               // обнуляем таймер, подготовка не считается

    for i := 0; i < b.N; i++ {
        search(data, "target")
    }
}
```

---

## Рабочий пример

```bash
cd example
go test -bench=. -benchmem ./...
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `09-performance/9.1-benchmarks/tasks/`.

### Задание 1 - Сравни конкатенацию строк

Напиши бенчмарки для трёх способов сборки строки из 1000 кусков:
1. Через `+=`
2. Через `strings.Builder`
3. Через `strings.Join`

Открой [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/09-performance/9.1-benchmarks/tasks/task01/). Запусти с `-benchmem` и объясни разницу в аллокациях.

### Задание 2 - Найди узкое место

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/09-performance/9.1-benchmarks/tasks/task02/) есть функция `ProcessUsers(users []User) []string`. Напиши бенчмарк, запусти его, найди узкое место и оптимизируй. Проверь что стало быстрее через `benchstat`.
