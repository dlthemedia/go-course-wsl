# 12.5. Пакет unsafe: когда правила не работают

`unsafe` позволяет обойти систему типов Go. Это нужно крайне редко - в низкоуровневом коде, системных библиотеках, при интеграции с C. В обычной бизнес-логике `unsafe` - признак проблемы в дизайне.

---

## Что даёт unsafe

```go
import "unsafe"

unsafe.Sizeof(x)    // размер типа в байтах (как в C sizeof)
unsafe.Alignof(x)   // выравнивание типа
unsafe.Offsetof(s.f) // смещение поля f в структуре s
unsafe.Pointer(x)   // конвертация любого указателя в unsafe.Pointer
```

---

## Конвертация между типами без копирования

Классический пример: конвертировать `[]byte` в `string` без аллокации. `string(b)` создаёт копию. `unsafe` - нет:

```go
// string и []byte имеют одинаковый layout в памяти
func bytesToString(b []byte) string {
    return *(*string)(unsafe.Pointer(&b))
}

// Осторожно: строка должна быть иммутабельной!
// Если исходный []byte изменится - строка тоже изменится (нарушение инварианта Go)
```

В Go 1.20+ для этого есть безопасные функции:

```go
s := unsafe.String(&b[0], len(b)) // Go 1.20+, без копирования
b := unsafe.Slice(unsafe.SliceData(s), len(s)) // string > []byte
```

---

## Доступ к полям структуры по смещению

```go
type Point struct {
    X int32
    Y int32
}

p := Point{X: 1, Y: 2}

// Читаем Y через арифметику указателей
yPtr := (*int32)(unsafe.Pointer(
    uintptr(unsafe.Pointer(&p)) + unsafe.Offsetof(p.Y),
))
fmt.Println(*yPtr) // 2
```

Важно: нельзя сохранять `uintptr` в переменную между операциями - GC может переместить объект:

```go
// НЕПРАВИЛЬНО: GC может переместить p между строками
ptr := uintptr(unsafe.Pointer(&p))
// ... GC работает здесь ...
yPtr := (*int32)(unsafe.Pointer(ptr + 4)) // ptr теперь указывает в никуда!

// ПРАВИЛЬНО: всё в одном выражении
yPtr := (*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&p)) + unsafe.Offsetof(p.Y)))
```

---

## Выравнивание структур

`unsafe.Sizeof` помогает понять как Go размещает структуру в памяти:

```go
type Bad struct {
    a bool   // 1 байт
             // 7 байт padding
    b float64 // 8 байт
    c bool   // 1 байт
             // 7 байт padding
}
// Итого: 24 байта

type Good struct {
    b float64 // 8 байт
    a bool    // 1 байт
    c bool    // 1 байт
              // 6 байт padding
}
// Итого: 16 байт - на треть меньше!
```

Порядок полей в структуре влияет на размер. Инструмент `fieldalignment` из `golang.org/x/tools` показывает неоптимальные структуры:

```bash
go install golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest
fieldalignment ./...
```

---

## cgo: интеграция с C

`unsafe` используется при работе с cgo - вызов C-кода из Go:

```go
/*
#include <stdio.h>
void printHello(const char* name) {
    printf("Hello, %s!\n", name);
}
*/
import "C"
import "unsafe"

func main() {
    name := C.CString("Go")
    defer C.free(unsafe.Pointer(name)) // обязательно освободить!
    C.printHello(name)
}
```

```bash
CGO_ENABLED=1 go build  # cgo отключён по умолчанию в некоторых окружениях
```

---

## Правила использования unsafe

```
❌ В бизнес-логике
❌ Для "оптимизации" без замеров (сначала измерь в бенчмарке)
❌ Хранить uintptr в переменных между операциями
✅ Конвертация string↔[]byte в горячем пути (с доказанным профилем)
✅ Работа с данными из C (cgo)
✅ Системные библиотеки (runtime, reflect, sync/atomic внутри)
✅ Оптимизация структур (fieldalignment)
```

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

### Задание 1 - Оптимизация структур

В `tasks/task01/` есть набор структур с неоптимальным выравниванием. Запусти `fieldalignment`, перестрой поля, измерь разницу в `unsafe.Sizeof`. Убедись что логика не изменилась (тесты зелёные).

### Задание 2 - string без копирования

В `tasks/task02/` есть функция-парсер, которая в горячем цикле конвертирует `[]byte` в `string` для поиска в словаре. Замерь аллокации (бенчмарк с `-benchmem`), перепиши через `unsafe.String` (Go 1.20+), сравни результаты.
