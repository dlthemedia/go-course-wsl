# 12.4. Кодогенерация: go generate, stringer, mockgen

Писать однотипный boilerplate-код вручную - скучно и ненадёжно. Кодогенерация автоматизирует это: одна команда создаёт сотни строк правильного кода.

---

## go generate: запуск генераторов

`go generate` - это просто команда, которая читает специальные комментарии в коде и выполняет их:

```go
//go:generate stringer -type=Status
//go:generate mockgen -source=repository.go -destination=mock_repository.go
```

```bash
go generate ./...  # запустить все генераторы в проекте
```

Сгенерированные файлы коммитят в git (они нужны при сборке) и помечают заголовком `// Code generated ... DO NOT EDIT.`

---

## stringer: автоматические String() для iota

Когда у тебя есть `type Status int` с `iota` - без `String()` в логах будет просто число. `stringer` генерирует его автоматически:

```go
//go:generate stringer -type=Status -linecomment

type Status int

const (
    StatusNew     Status = iota // новый
    StatusPending               // в обработке
    StatusDone                  // выполнен
    StatusFailed                // ошибка
)
```

```bash
go install golang.org/x/tools/cmd/stringer@latest
go generate ./...
```

Генерирует `status_string.go` с методом `String()`, который возвращает правильные названия:
```go
func (s Status) String() string {
    // внутри - таблица названий и срез по ней, без switch
}
```

Теперь `fmt.Println(StatusDone)` выводит `"выполнен"`, а не `"2"`.

---

## mockgen: генерация моков для интерфейсов

В разделе 6.3 мы писали моки руками. `mockgen` делает это автоматически:

```go
// repository.go
//go:generate mockgen -source=$GOFILE -destination=mock_$GOFILE -package=$GOPACKAGE

type UserRepository interface {
    FindByID(ctx context.Context, id int) (*User, error)
    Save(ctx context.Context, user *User) error
    Delete(ctx context.Context, id int) error
}
```

```bash
go install go.uber.org/mock/mockgen@latest
go generate ./...
```

Использование в тесте:

```go
func TestGetUser(t *testing.T) {
    ctrl := gomock.NewController(t)

    repo := mock_repository.NewMockUserRepository(ctrl)
    repo.EXPECT().
        FindByID(gomock.Any(), 42).
        Return(&User{ID: 42, Name: "Аня"}, nil)

    svc := NewUserService(repo)
    user, err := svc.GetUser(context.Background(), 42)

    assert.NoError(t, err)
    assert.Equal(t, "Аня", user.Name)
}
```

Преимущество перед ручными моками: при изменении интерфейса достаточно перезапустить `go generate` - мок обновится автоматически.

---

## Написать свой генератор

Для более сложных задач пишут собственные генераторы. Генератор - обычная Go-программа, которая читает AST (дерево синтаксиса) и пишет файл:

```go
// tools/gen-validators/main.go

package main

import (
    "go/ast"
    "go/parser"
    "go/token"
    "os"
)

func main() {
    fset := token.NewFileSet()
    f, err := parser.ParseFile(fset, os.Args[1], nil, parser.ParseComments)
    if err != nil {
        panic(err)
    }

    // Обходим AST, находим структуры с нужными тегами
    ast.Inspect(f, func(n ast.Node) bool {
        // ... анализируем и генерируем код
        return true
    })
}
```

Этот подход используют `protoc-gen-go`, `ent`, `wire` и многие другие инструменты.

---

## protoc-gen-go: генерация из Protobuf

В разделе 5.5 уже используется protobuf. Генерация Go-кода из `.proto`:

```bash
protoc --go_out=. --go-grpc_out=. api/service.proto
```

Создаёт `service.pb.go` и `service_grpc.pb.go` - структуры, сериализацию и gRPC-интерфейсы. Никогда не редактируй эти файлы вручную.

---

## Рабочий пример

```bash
cd example
go generate ./...
go build ./...
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `12-internals/12.4-codegen/tasks/`.

### Задание 1 - stringer для типов

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/12-internals/12.4-codegen/tasks/task01/) есть несколько типов на iota: `OrderStatus`, `PaymentMethod`, `DeliveryType`. Настрой `go:generate` с `stringer`, запусти, убедись что в тестах типы печатаются понятными строками.

### Задание 2 - mockgen и тесты

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/12-internals/12.4-codegen/tasks/task02/) есть сервис с тремя интерфейсами-зависимостями. Добавь `go:generate` с `mockgen`, сгенерируй моки, перепиши существующие тесты с ручными моками на сгенерированные.
