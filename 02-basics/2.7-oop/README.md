# 2.7. ООП в Go: структуры, методы и интерфейсы

Go намеренно не имеет классического ООП с наследованием. Вместо этого - **композиция**: собираешь нужное поведение из маленьких независимых частей.

---

## Структура + методы = "класс"

```go
type BankAccount struct {
    owner   string
    balance float64
}

// Конструктор - просто функция NewXxx по соглашению
func NewBankAccount(owner string) *BankAccount {
    return &BankAccount{owner: owner}
}

// Метод с указательным получателем - может изменять поля
func (a *BankAccount) Deposit(amount float64) {
    a.balance += amount
}

func (a *BankAccount) Withdraw(amount float64) error {
    if a.balance < amount {
        return fmt.Errorf("недостаточно средств: %.2f < %.2f", a.balance, amount)
    }
    a.balance -= amount
    return nil
}

// Метод с значимым получателем - только читает, не меняет
func (a BankAccount) Balance() float64 {
    return a.balance
}
```

**Правило получателя:** если метод меняет поля - `*BankAccount`. Если только читает - можно `BankAccount`, но на практике используй `*` везде для консистентности.

---

## Интерфейс - контракт без "implements"

```go
type Account interface {
    Deposit(float64)
    Withdraw(float64) error
    Balance() float64
}
```

`*BankAccount` автоматически реализует `Account` - не нужно писать `implements`. У `Deposit` и `Withdraw` указательный получатель, поэтому в `Account` передаётся `&BankAccount{...}`, а не значение: у самого значения `BankAccount` этих методов в наборе нет. Это называется **duck typing**: "если у него есть все нужные методы - это тот тип".

```go
// Функция работает с любым Account - BankAccount, SavingsAccount, MockAccount в тестах
func printStatement(a Account) {
    fmt.Printf("Баланс: %.2f ₽\n", a.Balance())
}
```

Совет: держи интерфейсы маленькими. `io.Reader` - один метод `Read`. `io.Writer` - один метод `Write`. Это мощнее, чем один большой интерфейс.

---

## Embedding вместо наследования

```go
type Animal struct {
    Name string
}

func (a *Animal) Describe() string {
    return fmt.Sprintf("Я - %s", a.Name)
}

type Dog struct {
    Animal        // встраивание - Dog получает поля и методы Animal
    Breed  string
}

// Собственный метод Dog: у Animal метода Speak нет, переопределять нечего
func (d *Dog) Speak() string {
    return d.Name + ": Гав!"
}

rex := Dog{Animal: Animal{Name: "Рекс"}, Breed: "лабрадор"}
fmt.Println(rex.Describe())  // Я - Рекс (метод из Animal)
fmt.Println(rex.Speak())     // Рекс: Гав! (собственный метод)
fmt.Println(rex.Name)        // Рекс (поле доступно напрямую)
```

Embedding - это не наследование. `Dog` не является подтипом `Animal`. Это просто удобное переиспользование полей и методов.

---

## Композиция через интерфейсы

Вместо иерархии классов - набор независимых интерфейсов:

```go
type Stringer interface {
    String() string
}

type Saver interface {
    Save() error
}

// Структура реализует оба интерфейса
type User struct {
    Name  string
    Email string
}

func (u *User) String() string  { return fmt.Sprintf("%s <%s>", u.Name, u.Email) }
func (u *User) Save() error     { /* сохранить в БД */ return nil }
```

---

## Связь с заданием 6.2

Задание `6.2-clean-arch` - это и есть ООП в Go на практике:
- `domain.Product` - структура с методом `Validate()`
- `ProductRepository` - интерфейс (контракт)
- `InMemoryProductRepository` - реализация интерфейса
- `ProductService` - структура, зависящая от интерфейса, а не конкретной реализации

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

### Задание 1 - Стек

Реализуй структуру `Stack` для целых чисел с методами:
- `Push(val int)` - добавить элемент
- `Pop() (int, error)` - забрать верхний элемент (ошибка если пустой)
- `Peek() (int, error)` - посмотреть верхний элемент без удаления
- `Len() int` - количество элементов
- `IsEmpty() bool`

Открой [`tasks/task01/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.7-oop/tasks/task01/main.go).

### Задание 2 - Фигуры

Создай интерфейс `Shape` с методами `Area() float64` и `Perimeter() float64`. Реализуй его для `Circle` (поле `Radius`) и `Rectangle` (поля `Width`, `Height`). Напиши функцию `printShapeInfo(name string, s Shape)`, которая выводит название фигуры, её площадь и периметр с двумя знаками после запятой. В `main` вызови её для `Circle{Radius: 5}` и `Rectangle{Width: 4, Height: 6}`.

Открой [`tasks/task02/main.go`](https://github.com/Go-Courses-Tasks/go-course-tasks/blob/main/02-basics/2.7-oop/tasks/task02/main.go).

Ожидаемый вывод:
```
Круг: площадь=78.54, периметр=31.42
Прямоугольник: площадь=24.00, периметр=20.00
```
