# 10.4. Rate limiting и circuit breaker

Два паттерна защиты сервиса: rate limiting защищает твой сервис от перегрузки снаружи, circuit breaker защищает от каскадных отказов внутри.

---

## Rate limiting: ограничение частоты запросов

### Token bucket: стандартный алгоритм

Представь ведро с токенами. Токены добавляются с постоянной скоростью. Каждый запрос тратит токен. Если токенов нет - запрос отклоняется.

Пакет `golang.org/x/time/rate` (не входит в стандартную библиотеку, ставится через `go get golang.org/x/time/rate`):

```go
import "golang.org/x/time/rate"

// 100 запросов в секунду, всплески до 200
limiter := rate.NewLimiter(rate.Limit(100), 200)

func handler(w http.ResponseWriter, r *http.Request) {
    if !limiter.Allow() {
        http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
        return
    }
    // обрабатываем запрос
}
```

### Rate limiting per IP

Один лимитер на всех - грубо. Обычно лимитируют по IP или по user ID:

```go
type IPLimiter struct {
    mu       sync.Mutex
    limiters map[string]*rate.Limiter
}

func (l *IPLimiter) Get(ip string) *rate.Limiter {
    l.mu.Lock()
    defer l.mu.Unlock()

    if lim, ok := l.limiters[ip]; ok {
        return lim
    }

    lim := rate.NewLimiter(rate.Limit(10), 30) // 10 req/s, burst 30
    l.limiters[ip] = lim
    return lim
}
```

Записи из этой map никуда не удаляются. Для публичного API с большим числом адресов чисти их по таймеру или храни состояние в Redis.

В продакшне state лучше хранить в Redis - иначе при нескольких репликах каждая считает по-своему.

---

## Circuit breaker: автоматический "предохранитель"

Если зависимость (база данных, внешний API) начала тормозить или падать - не нужно продолжать слать к ней запросы. Circuit breaker "размыкает цепь" при превышении порога ошибок.

Три состояния:
- **Closed** (норма): запросы проходят, считаем ошибки
- **Open** (авария): запросы немедленно отклоняются без обращения к зависимости
- **Half-Open** (восстановление): пробуем один запрос, если успешно - переходим в Closed

```go
import "github.com/sony/gobreaker"

cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "payment-service",
    MaxRequests: 3,       // в Half-Open состоянии пропускаем 3 запроса
    Interval:    10 * time.Second, // сбрасываем счётчик ошибок каждые 10s
    Timeout:     30 * time.Second, // через 30s Open > Half-Open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures >= 5 // 5 ошибок подряд > Open
    },
    OnStateChange: func(name string, from, to gobreaker.State) {
        log.Printf("Circuit breaker %s: %v > %v", name, from, to)
    },
})

func callPayment(req PaymentRequest) (*PaymentResponse, error) {
    result, err := cb.Execute(func() (any, error) {
        return paymentClient.Charge(req)
    })
    if err != nil {
        if err == gobreaker.ErrOpenState || err == gobreaker.ErrTooManyRequests { // Open и Half-Open
            return nil, fmt.Errorf("платёжный сервис временно недоступен")
        }
        return nil, err
    }
    return result.(*PaymentResponse), nil
}
```

---

## Retry с экспоненциальной задержкой

Circuit breaker хорошо сочетается с retry. Но ретраи без задержки могут усугубить ситуацию - нужен экспоненциальный backoff:

```go
func withRetry(ctx context.Context, maxAttempts int, fn func() error) error {
    var err error
    for i := 0; i < maxAttempts; i++ {
        if err = fn(); err == nil {
            return nil
        }

        if i == maxAttempts-1 {
            break
        }

        delay := time.Duration(1<<uint(i)) * 100 * time.Millisecond // 100ms, 200ms, 400ms...
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(delay):
        }
    }
    return fmt.Errorf("все %d попытки исчерпаны: %w", maxAttempts, err)
}
```

---

## Рабочий пример

```bash
cd example
go run main.go
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `10-production/10.4-ratelimit/tasks/`.

### Задание 1 - Rate limiter middleware

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.4-ratelimit/tasks/task01/) есть HTTP-сервер. Реализуй middleware, который ограничивает 5 запросов в секунду per IP. При превышении - 429 с заголовком `Retry-After`.

### Задание 2 - Circuit breaker для внешнего API

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.4-ratelimit/tasks/task02/) есть клиент к внешнему API (который иногда падает). Оберни вызовы в circuit breaker. Добавь retry с экспоненциальным backoff. Напиши тест, который симулирует серию отказов и проверяет что circuit breaker переходит в Open.
