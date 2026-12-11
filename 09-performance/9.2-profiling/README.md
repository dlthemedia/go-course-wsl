# 9.2. Профилирование: pprof и flame graphs

Бенчмарк говорит "эта функция медленная". Профилировщик говорит "вот конкретная строка, которая тормозит".

---

## Два вида профилей

**CPU-профиль** - где программа проводит время:
```bash
go test -bench=. -cpuprofile=cpu.prof ./...
go tool pprof cpu.prof
```

**Heap-профиль** - где программа выделяет память:
```bash
go test -bench=. -memprofile=mem.prof ./...
go tool pprof mem.prof
```

---

## pprof в работающем HTTP-сервере

Самый полезный способ - профилировать продакшн-сервис без остановки. Добавь один импорт:

```go
import _ "net/http/pprof" // регистрирует /debug/pprof/ эндпоинты
```

Теперь можно снять профиль с живого сервера:

```bash
# CPU: снимаем 30 секунд
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Heap: текущее состояние памяти
go tool pprof http://localhost:6060/debug/pprof/heap

# Горутины: посмотреть утечки
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

В продакшне `/debug/pprof/` нужно закрыть от внешнего мира - там есть информация о внутренних адресах.

---

## Анализ профиля

После `go tool pprof file.prof` открывается интерактивная консоль:

```
(pprof) top10          # топ 10 самых "дорогих" функций
(pprof) list myFunc    # показать построчно сколько времени в myFunc
(pprof) web            # открыть граф вызовов в браузере (нужен graphviz)
```

**Flame graph** - самый наглядный способ. Ширина полосы = время. Смотришь на самые широкие "плато" - это и есть узкие места.

```bash
# Открыть интерактивный веб-интерфейс
go tool pprof -http=:8080 cpu.prof
```

---

## Виды профилей: что искать и где

| Профиль | Эндпоинт | Что показывает | Когда снимать |
|---------|----------|----------------|---------------|
| `profile` (CPU) | `/debug/pprof/profile?seconds=30` | где процессор проводит время | высокий CPU, тормозят эндпоинты |
| `heap` (inuse) | `/debug/pprof/heap` | текущие "живые" аллокации | постоянно растёт RSS, подозрение на leak |
| `allocs` | `/debug/pprof/allocs` | **все** аллокации с начала программы | высокое GC-давление, `benchmem` показывает allocs/op |
| `goroutine` | `/debug/pprof/goroutine?debug=2` | все горутины со стеками | растёт `go_goroutines`, подозрение на утечку |
| `block` | `/debug/pprof/block` | где горутины **блокируются** на каналах/мьютексах | большая задержка, непонятно почему |
| `mutex` | `/debug/pprof/mutex` | где горутины **ждут** мьютексы | конкуренция, профиль CPU показывает sync.Lock |
| `threadcreate` | `/debug/pprof/threadcreate` | создание OS-тредов | необычно много тредов |

`heap` vs `allocs` - самая частая путаница. `heap` по умолчанию показывает `inuse_space` (что живёт сейчас), `allocs` - сумму за всё время работы. В интерактиве можно переключить режим: `go tool pprof -alloc_objects heap.prof`.

### block и mutex: их надо включить

В отличие от CPU/heap, эти профили по умолчанию **выключены** из-за оверхеда. Включи в начале программы:

```go
import "runtime"

runtime.SetBlockProfileRate(1)     // 1 = сэмплировать каждое событие блокировки
runtime.SetMutexProfileFraction(1) // 1 = сэмплировать каждое событие contention
```

В продакшне обычно ставят не 1, а, например, 100 - чтобы снизить оверхед.

### goroutine profile: ловим утечки

Самый простой способ найти утечку горутин в проде:

```bash
# debug=2 печатает полные стеки всех горутин в текстовом виде
curl http://localhost:6060/debug/pprof/goroutine?debug=2 > before.txt
# ... нагружаем ...
curl http://localhost:6060/debug/pprof/goroutine?debug=2 > after.txt
diff before.txt after.txt
```

Если после отработки нагрузки количество горутин не вернулось к базовому - есть утечка. Стеки покажут, где они зависли.

---

## trace: когда pprof недостаточно

`pprof` показывает где тратится CPU. `trace` показывает что происходит во времени - задержки, блокировки горутин, сборки мусора:

```go
import "runtime/trace"

f, _ := os.Create("trace.out")
trace.Start(f)
defer trace.Stop()

// ... код который хочешь изучить ...
```

```bash
go tool trace trace.out
```

Открывает браузер с временной шкалой: видно каждую горутину, каждую GC-паузу, каждую блокировку.

---

## Рабочий пример

```bash
cd example
go run main.go
# В другом терминале:
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `09-performance/9.2-profiling/tasks/`.

### Задание 1 - Найди утечку горутин

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/09-performance/9.2-profiling/tasks/task01/) есть HTTP-сервер. Нагрузи его через `hey` или `wrk`, сними профиль горутин (`/debug/pprof/goroutine`), найди и исправь утечку.

### Задание 2 - Flame graph

Возьми код из задания 9.1 (ProcessUsers). Сними CPU-профиль, открой flame graph через `go tool pprof -http=:8080`, найди самую горячую функцию и оптимизируй её.

---

## Вопросы для самопроверки

> Ответь вслух или письменно - это другой уровень понимания, чем просто читать.

1. **CPU vs heap profile.** Какой профиль отвечает на вопрос "где процессор"? А на вопрос "почему GC работает постоянно"?
2. **`heap` vs `allocs`.** В чём разница? Если RSS растёт - какой смотреть? Если high GC pressure - какой?
3. **`inuse_space` vs `alloc_objects`.** Когда смотреть количество объектов, а когда байты? Почему это разные картины?
4. **Block и mutex профили.** Почему они выключены по умолчанию? Как включить? Что показывает `block` то, что не показывает CPU-профиль?
5. **Goroutine leak.** По каким признакам в `/debug/pprof/goroutine` видно, что это именно утечка, а не нормальная работа? Какие типовые стеки у "зависших" горутин?
6. **`pprof` в проде.** Какие риски у публично открытого `/debug/pprof/`? Как правильно его отдавать?
7. **`trace` vs `pprof`.** Какой вопрос ты задашь `trace`, а не `pprof`? Приведи пример симптома, где `trace` обязателен.
8. **Flame graph.** Как читать ширину и глубину столбиков? Что означает "плато" в верхней части графика?
9. **Бенчмарк > профиль.** Как из одного `go test -bench` получить и CPU, и heap-профиль? Какие флаги?
10. **`top` vs `list` в pprof.** Что показывает каждая команда? Когда `list functionName` важнее, чем `top`?
