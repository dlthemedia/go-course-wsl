# 2.6. Ошибки: создание, обёртка и обработка

В Go нет исключений. Ошибка - это обычное значение, которое функция возвращает вместе с результатом. Вызывающий код обязан проверить его.

---

## Базовый паттерн

```go
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doSomething: %w", err)
}
```

`%w` - "обёртка": сохраняет оригинальную ошибку внутри новой, позволяя позже её распаковать.

---

## Сигнальные ошибки (sentinel errors)

Предопределённые значения, по которым можно сравнивать:

```go
var ErrNotFound = errors.New("not found")
var ErrPermission = errors.New("permission denied")

func findUser(id int) (*User, error) {
    if id <= 0 {
        return nil, ErrNotFound
    }
    // ...
}

// Проверка через errors.Is - ищет в цепочке обёрток
err := fmt.Errorf("service: %w", ErrNotFound)
fmt.Println(errors.Is(err, ErrNotFound)) // true
```

`errors.Is` работает через цепочку обёрток (`%w`), а не просто `==`.

---

## Типизированные ошибки

Когда нужно передать в ошибке дополнительные данные:

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("поле %q: %s", e.Field, e.Message)
}

func validateEmail(email string) error {
    if !strings.Contains(email, "@") {
        return &ValidationError{Field: "email", Message: "неверный формат"}
    }
    return nil
}
```

---

## errors.As: достать типизированную ошибку

`errors.As` находит в цепочке ошибку нужного типа и записывает её в переменную:

```go
err := fmt.Errorf("createUser: %w", &ValidationError{
    Field:   "email",
    Message: "неверный формат",
})

var valErr *ValidationError
if errors.As(err, &valErr) {
    // valErr - уже конкретный *ValidationError с полями
    fmt.Printf("ошибка поля %s: %s\n", valErr.Field, valErr.Message)
    // > можно вернуть 400 Bad Request с нужным телом
}
```

### errors.Is vs errors.As

| | Когда использовать |
|---|---|
| `errors.Is(err, ErrNotFound)` | Сравнить с конкретным **значением** ошибки |
| `errors.As(err, &target)` | Получить поля конкретного **типа** ошибки |

---

## Цепочка обёрток

```go
// Repository
func (r *repo) Find(id int) (*User, error) {
    // ...
    return nil, fmt.Errorf("repo.Find id=%d: %w", id, ErrNotFound)
}

// Service
func (s *service) GetUser(id int) (*User, error) {
    u, err := s.repo.Find(id)
    if err != nil {
        return nil, fmt.Errorf("service.GetUser: %w", err)
    }
    return u, nil
}

// Handler
u, err := svc.GetUser(42)
if errors.Is(err, ErrNotFound) {
    http.Error(w, "user not found", http.StatusNotFound)
    return
}
```

Ошибка путешествует снизу вверх, обрастая контекстом. `errors.Is` пробивается через все обёртки.

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

### Задание 1 - Типизированная ошибка валидации

Реализуй тип `ValidationError` с полями `Field` и `Message`. Напиши функцию `validateUser(name, email string) error`, которая возвращает `*ValidationError` при невалидных данных. В `main()` поймай ошибку через `errors.As` и выведи поля.

Открой [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.6-errors/tasks/task01/main.go).

Ожидаемый вывод:
```
ошибка валидации: поле "email" - неверный формат (нет @)
```

### Задание 2 - Цепочка ошибок

Реализуй три слоя: `repository > service > handler`. Repository возвращает `ErrNotFound`. Service оборачивает через `%w`. Handler проверяет через `errors.Is` и выводит HTTP-статус. Также добавь проверку через `errors.As` для `ValidationError`.

Открой [`tasks/task02/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.6-errors/tasks/task02/main.go).

---

## Цепочка ошибок: визуально

```
repository     >  fmt.Errorf("get user %d: %w", id, ErrNotFound)
                           ↓
service        >  fmt.Errorf("service.GetUser: %w", repoErr)
                           ↓
handler        >  errors.Is(err, ErrNotFound)  > true  > HTTP 404

Цепочка в памяти:
  "service.GetUser: get user 42: not found"
   [service]        [repo]          [sentinel]

errors.Is() находит ErrNotFound в любом звене цепочки.
errors.Unwrap() распаковывает только один уровень
```

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-errors](https://github.com/Go-Courses-Tasks/go-course-tasks-errors)** - задачи по обработке ошибок:

```
Что внутри:
• Sentinel-ошибки и errors.Is
• Типизированные ошибки и errors.As
• Wrapping цепочек через %w
• errors.Join (несколько ошибок сразу)
• Паника vs error: когда что уместно
```
