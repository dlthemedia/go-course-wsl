# 10.1. Graceful shutdown: корректное завершение

Когда Kubernetes перезапускает под или приходит сигнал `SIGTERM` - сервис должен завершиться корректно: дообработать текущие запросы, закрыть соединения с БД, слить буферы логов. Просто `os.Exit(1)` обрывает всё на середине.

---

## Как это работает

1. Kubernetes (или ты вручную) посылает сигнал `SIGTERM`
2. Сервис перестаёт принимать новые запросы
3. Ждёт завершения текущих (таймаут обычно 30 секунд)
4. Закрывает соединения с БД, брокерами, флашит логи
5. Выходит с кодом 0

---

## Ловим сигнал операционной системы

```go
func main() {
    srv := &http.Server{Addr: ":8080", Handler: router}

    // Запускаем сервер в горутине
    go func() {
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            log.Fatal(err)
        }
    }()

    // Ждём сигнала завершения
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("Завершение: ждём текущие запросы...")

    // Даём 30 секунд на завершение текущих запросов
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Сервер не успел завершиться:", err)
    }

    log.Println("Сервер остановлен")
}
```

`srv.Shutdown(ctx)` - встроенный метод `net/http`: перестаёт принимать новые соединения и ждёт пока завершатся активные.

---

## Несколько ресурсов при завершении

В реальном сервисе нужно закрыть несколько вещей: HTTP-сервер, соединение с БД, фоновые воркеры. Порядок важен:

```go
// Сначала останавливаем приём новых запросов
if err := srv.Shutdown(ctx); err != nil {
    log.Println("Ошибка HTTP shutdown:", err)
}

// Затем закрываем зависимости
if err := db.Close(); err != nil {
    log.Println("Ошибка закрытия БД:", err)
}

// Последним - логгер (чтобы успел записать всё)
logger.Sync()
```

---

## Graceful shutdown воркеров

Если в сервисе есть фоновые горутины (обработка очереди, периодические задачи) - их тоже нужно остановить. Стандартный способ - контекст:

```go
ctx, cancel := context.WithCancel(context.Background())

// Воркер проверяет контекст
go func() {
    for {
        select {
        case <-ctx.Done():
            log.Println("Воркер остановлен")
            return
        case job := <-jobsCh:
            process(job)
        }
    }
}()

// При shutdown
cancel() // сигнализируем всем воркерам
wg.Wait() // ждём их завершения
```

---

## Рабочий пример

```bash
cd example
go run main.go
# В другом терминале:
kill -SIGTERM <pid>  # или просто Ctrl+C
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `10-production/10.1-shutdown/tasks/`.

### Задание 1 - HTTP-сервер с graceful shutdown

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.1-shutdown/tasks/task01/) есть простой HTTP-сервер без graceful shutdown. Добавь его. Убедись что запрос, который идёт в момент получения SIGTERM, успевает завершиться (имитируй через `time.Sleep` в обработчике).

### Задание 2 - Shutdown с воркером и БД

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.1-shutdown/tasks/task02/) есть сервис с HTTP-сервером, фоновым воркером и mock-соединением с БД. Реализуй корректный shutdown всех трёх компонентов в правильном порядке.
