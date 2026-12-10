# 6.3. Тестирование в Go

В Go тестирование встроено в язык - не нужно устанавливать отдельные библиотеки. Файл с тестами называется `something_test.go`, и `go test` запустит всё автоматически.

---

## Базовый тест

```go
// math_test.go
package math

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d, хотели 5", result)
    }
}
```

Запуск:
```bash
go test ./...              # все тесты в проекте
go test -v ./...           # с подробным выводом
go test -run TestAdd ./... # только конкретный тест
```

---

## Табличные тесты: проверяй много случаев сразу

Вместо того чтобы писать отдельную функцию для каждого случая, создают таблицу входных данных и ожидаемых результатов:

```go
func TestAdd(t *testing.T) {
    cases := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"положительные", 2, 3, 5},
        {"отрицательные", -1, -2, -3},
        {"ноль", 0, 5, 5},
        {"большие числа", 1000, 2000, 3000},
    }

    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            got := Add(tc.a, tc.b)
            if got != tc.expected {
                t.Errorf("Add(%d, %d) = %d, хотели %d", tc.a, tc.b, got, tc.expected)
            }
        })
    }
}
```

`t.Run` создаёт подтесты. Запустить только один: `go test -run TestAdd/положительные`.

---

## Моки: подменяем зависимости в тестах

Представим интерфейс `OrderRepository` - как `UserRepository` из раздела 6.2, только для заказов. Он позволяет создать "поддельный" репозиторий специально для тестов:

```go
type mockOrderRepository struct {
    orders map[int]domain.Order
}

func (m *mockOrderRepository) Save(order domain.Order) (domain.Order, error) {
    order.ID = 1
    m.orders[1] = order
    return order, nil
}
// ... остальные методы интерфейса
```

Теперь для теста сервиса не нужна база данных:

```go
func TestCreateOrder(t *testing.T) {
    repo := &mockOrderRepository{orders: make(map[int]domain.Order)}
    svc := service.NewOrderService(repo)

    order, err := svc.CreateOrder(1, 1500.00)
    // ...
}
```

---

## Фаззинг: Go находит баги сам

Фаззинг - это когда Go сам генерирует случайные входные данные и пытается "сломать" твою функцию. Встроен начиная с Go 1.18.

```go
func FuzzParse(f *testing.F) {
    // Начальные случаи (seed)
    f.Add("обычная строка")
    f.Add("")
    f.Add("   ")

    f.Fuzz(func(t *testing.T, input string) {
        // Функция не должна паниковать ни при каком вводе
        result, err := Parse(input)
        if err == nil && result == "" {
            t.Error("Parse вернул пустую строку без ошибки")
        }
    })
}
```

Запуск:
```bash
go test -fuzz=FuzzParse -fuzztime=30s
```

Go будет 30 секунд генерировать случайные строки. Если найдёт падение - сохранит его в `testdata/fuzz/`.

---

## Рабочий пример

```bash
cd example
go test -v ./...
```

---

## Задания

### Задание 1 - Табличные тесты для парсера

В [`tasks/task01`](https://github.com/Go-Courses-Tasks/go-course-tasks/tree/main/06-architecture/6.3-testing/tasks/task01) есть функция `ParsePrice(s string) (float64, error)`, которая парсит строку вроде `"1 500,50 руб."` в число `1500.50`.

Напиши табличные тесты для неё: проверь нормальные случаи, граничные и некорректные входные данные.

Запусти: `go test -v ./...`

### Задание 2 - Фаззинг парсера

Для той же функции `ParsePrice` напиши фаззинг-тест. Убедись что функция никогда не паникует - только возвращает ошибку.

Запусти 10 секунд: `go test -fuzz=FuzzParsePrice -fuzztime=10s`
