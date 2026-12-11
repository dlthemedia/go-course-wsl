# 12.3. Рефлексия: reflect и interface{} под капотом

Рефлексия позволяет программе исследовать и изменять свою структуру во время выполнения. Это основа для JSON-сериализации, ORM, тестовых фреймворков и dependency injection.

---

## Как устроен interface{} под капотом

Интерфейс в Go - это два указателя:

```
interface{} = (type pointer, data pointer)
              ↑                ↑
         указатель на      указатель на
         метаданные типа   само значение
```

Именно поэтому `var err error = (*MyError)(nil)` не равно `nil` - тип-указатель есть, а значение nil.

---

## Основы reflect

Два главных типа: `reflect.Type` (что это за тип) и `reflect.Value` (что там за значение):

```go
x := 42

t := reflect.TypeOf(x)
fmt.Println(t.Kind())  // int
fmt.Println(t.Name())  // int

v := reflect.ValueOf(x)
fmt.Println(v.Int())   // 42
fmt.Println(v.Kind())  // int
```

---

## Инспекция структур

```go
type User struct {
    ID    int    `json:"id" db:"user_id"`
    Name  string `json:"name"`
    email string // неэкспортированное
}

func inspect(v any) {
    t := reflect.TypeOf(v)
    if t.Kind() == reflect.Ptr {
        t = t.Elem() // разыменовываем указатель
    }

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        if !field.IsExported() {
            continue
        }
        tag := field.Tag.Get("json")
        fmt.Printf("поле: %s, тип: %v, json тег: %s\n",
            field.Name, field.Type, tag)
    }
}

// поле: ID, тип: int, json тег: id
// поле: Name, тип: string, json тег: name
```

---

## Изменение значений через рефлексию

Чтобы менять значение, нужен указатель:

```go
func setField(obj any, name string, value any) error {
    v := reflect.ValueOf(obj)
    if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
        return fmt.Errorf("ожидается указатель на структуру")
    }

    field := v.Elem().FieldByName(name)
    if !field.IsValid() {
        return fmt.Errorf("поле %s не найдено", name)
    }
    if !field.CanSet() {
        return fmt.Errorf("поле %s нельзя установить (неэкспортированное?)", name)
    }

    field.Set(reflect.ValueOf(value))
    return nil
}

user := &User{ID: 1}
setField(user, "Name", "Аня")
fmt.Println(user.Name) // Аня
```

---

## Вызов методов через рефлексию

```go
func callMethod(obj any, method string, args ...any) ([]reflect.Value, error) {
    v := reflect.ValueOf(obj)
    m := v.MethodByName(method)
    if !m.IsValid() {
        return nil, fmt.Errorf("метод %s не найден", method)
    }

    in := make([]reflect.Value, len(args))
    for i, arg := range args {
        in[i] = reflect.ValueOf(arg)
    }

    return m.Call(in), nil
}
```

---

## Когда НЕ использовать рефлексию

Рефлексия медленная (в 10-100 раз медленнее прямого вызова) и лишает проверки типов на этапе компиляции. Используй её только когда без неё не обойтись:

```
✅ Сериализация/десериализация (JSON, YAML, protobuf)
✅ ORM маппинг строк БД в структуры
✅ Dependency injection фреймворки
✅ Тестовые утилиты (deep equal, mock генерация)
❌ Обычная бизнес-логика - лучше дженерики или интерфейсы
❌ Горячие пути (tight loops) - слишком медленно
```

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

### Задание 1 - Мини-JSON маршаллер

Реализуй функцию `Marshal(v any) ([]byte, error)` которая превращает структуру в JSON. Поддержи: string, int, bool, вложенные структуры, срезы, теги `json:"name"`. Без использования `encoding/json`.

Шаблон: [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/12-internals/12.3-reflection/tasks/task01/).

### Задание 2 - Простой DI контейнер

Реализуй функцию `Inject(target any, deps ...any) error`, которая через рефлексию находит в `target` поля-интерфейсы и заполняет их подходящими значениями из `deps`.

Шаблон: [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/12-internals/12.3-reflection/tasks/task02/).
