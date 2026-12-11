# 9.3. Оптимизация памяти: меньше аллокаций

Каждая аллокация в heap - это работа для сборщика мусора. Меньше аллокаций = меньше пауз = быстрее программа.

---

## Escape analysis: что уходит в heap

Компилятор Go решает, где хранить переменную: в stack (быстро, автоматически освобождается) или в heap (медленнее, требует GC).

Посмотреть решения компилятора:

```bash
go build -gcflags="-m" ./...
```

Вывод:
```
./main.go:12:6: moved to heap: user     # ушло в heap
./main.go:18:14: &User{} escapes to heap # ушло в heap
./main.go:25:10: does not escape         # осталось в stack
```

Переменная уходит в heap если:
- её адрес возвращается из функции
- она передаётся в интерфейс (в `fmt.Println(x)` строка, `float` и целые от 256 попадают в heap)
- горутина захватывает её через замыкание
- она слишком большая для stack

```go
// Такая строчка создаёт аллокацию - строка "боксируется" в interface{}
fmt.Println(s)

// В горячем коде - без упаковки в интерфейс:
buf = strconv.AppendInt(buf, int64(x), 10) // пишет число в байтовый слайс, аллокаций нет
// или используй slog/zap с типизированными полями

// А вот fmt.Fprintf аллокаций не экономит: у него те же ...any
fmt.Fprintf(os.Stdout, "%d\n", x)
```

---

## Предаллокация срезов и словарей

Самая частая лишняя аллокация - `append` который раз за разом расширяет срез:

```go
// Плохо: каждый append может создать новый массив
var result []User
for _, id := range ids {
    result = append(result, fetchUser(id))
}

// Хорошо: заранее выделяем нужный размер
result := make([]User, 0, len(ids))
for _, id := range ids {
    result = append(result, fetchUser(id))
}
```

То же для словарей:

```go
// Плохо: map будет расширяться и перехешировать
m := make(map[string]int)

// Хорошо: если знаем примерный размер
m := make(map[string]int, len(keys))
```

---

## sync.Pool: переиспользуй дорогие объекты

Раздел 4.3 уже знакомил с `sync.Pool`. В контексте оптимизации важно понять когда он реально помогает:

```go
var bufPool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

func processRequest(data []byte) string {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset() // ОБЯЗАТЕЛЬНО сбрасывать состояние
    defer bufPool.Put(buf)

    // ... работаем с buf ...
    return buf.String()
}
```

`sync.Pool` эффективен когда: объект дорого создавать (буфер, крупная структура), запросов много, объект живёт недолго.

`sync.Pool` НЕ поможет если: объект маленький, создаётся редко, или нужна гарантия сохранности между GC-циклами (объекты пула удаляет сборщик мусора).

---

## Избегай копирования больших структур

```go
type BigStruct struct {
    Data [1024]byte
    // ...
}

// Плохо: копируем 1 КБ при каждом вызове
func process(s BigStruct) { ... }

// Хорошо: передаём указатель
func process(s *BigStruct) { ... }
```

Но не злоупотребляй указателями - маленькие структуры (до ~3-4 полей) быстрее передавать по значению, потому что копирование в stack дешевле аллокации в heap.

---

## Строки и []byte: избегай лишних конвертаций

Преобразование `string` > `[]byte` и обратно обычно создаёт копию (исключения ниже):

```go
// Каждая строчка - аллокация
b := []byte(s)
s2 := string(b)

// Если нужно только читать - используй strings.Reader или bytes.Reader
// Если пишешь HTTP-handler, читай тело сразу в []byte один раз

// Исключение: в сравнении и в поиске по map компилятор копию убирает
if string(b) == "key" {
    _ = m[string(b)] // здесь аллокации нет
}
```

---

## Рабочий пример

```bash
cd example
go test -bench=. -benchmem ./...
go build -gcflags="-m" ./...
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `09-performance/9.3-memory/tasks/`.

### Задание 1 - Предаллокация

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/09-performance/9.3-memory/tasks/task01/) есть функция `buildIndex(docs []Document) map[string][]int`. Запусти бенчмарк, добавь предаллокацию, сравни через `benchstat`.

### Задание 2 - Pool для буферов JSON

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/09-performance/9.3-memory/tasks/task02/) есть обработчик, который при каждом запросе создаёт `json.Encoder` с новым `bytes.Buffer`. Перепиши через `sync.Pool`, убедись что аллокаций стало меньше.
