# 11.3. Идемпотентность и распределённые транзакции

В распределённых системах запросы могут дублироваться: сеть прервалась, клиент сделал retry, балансировщик переправил запрос дважды. Идемпотентный обработчик даёт одинаковый результат при повторных вызовах с теми же данными.

---

## Идемпотентный ключ

Самый простой подход: клиент передаёт уникальный ключ операции, сервер запоминает результат.

```go
func (h *PaymentHandler) Charge(w http.ResponseWriter, r *http.Request) {
    idempotencyKey := r.Header.Get("Idempotency-Key")
    if idempotencyKey == "" {
        http.Error(w, "Idempotency-Key header required", 400)
        return
    }

    // Проверяем: не выполняли ли уже эту операцию?
    cached, err := h.redis.Get(r.Context(), "idem:"+idempotencyKey).Bytes()
    if err == nil {
        // Уже выполняли - возвращаем тот же ответ
        w.Header().Set("X-Idempotent-Replayed", "true")
        w.Write(cached)
        return
    }

    // Выполняем операцию
    result, err := h.service.Charge(r.Context(), parseRequest(r))
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }

    // Сохраняем результат на 24 часа
    response := mustMarshal(result)
    h.redis.Set(r.Context(), "idem:"+idempotencyKey, response, 24*time.Hour)
    w.Write(response)
}
```

---

## Проблема двойной записи

Что если операция выполнилась, но сервер упал до сохранения результата в кеш? Клиент сделает retry, и операция выполнится дважды. Решение - транзакция: операция и сохранение ключа идемпотентности должны происходить атомарно.

```go
func (s *PaymentService) Charge(ctx context.Context, key string, req ChargeRequest) (*ChargeResult, error) {
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()

    // Проверяем и резервируем ключ в рамках транзакции
    var existingResult []byte
    err = tx.QueryRowContext(ctx,
        "INSERT INTO idempotency_keys (key, created_at) VALUES ($1, NOW()) "+
        "ON CONFLICT (key) DO UPDATE SET key = EXCLUDED.key "+
        "RETURNING result",
        key,
    ).Scan(&existingResult)
    if err != nil { // ключ не зарезервирован - операцию не выполняем
        return nil, err
    }

    if existingResult != nil {
        return unmarshal(existingResult), nil // уже выполняли
    }

    // Выполняем операцию
    result, err := s.processCharge(ctx, tx, req)
    if err != nil {
        return nil, err
    }

    // Сохраняем результат в той же транзакции
    if _, err := tx.ExecContext(ctx,
        "UPDATE idempotency_keys SET result = $1 WHERE key = $2",
        mustMarshal(result), key,
    ); err != nil {
        return nil, err
    }

    return result, tx.Commit()
}
```

---

## Saga: распределённые транзакции без 2PC

Классические транзакции (2PC) плохо работают в микросервисах - медленно и создают связность. Saga - альтернативный подход: серия локальных транзакций с компенсирующими действиями при отказе.

### Choreography-based saga (без оркестратора)

```mermaid
sequenceDiagram
    participant O as OrderService
    participant P as PaymentService
    participant I as InventoryService

    O->>P: OrderCreated
    P->>I: PaymentProcessed
    I-->>O: StockReserved ✓ готово

    Note over P,I: если ошибка:
    I->>P: StockFailed
    P->>O: PaymentRefunded
    O->>O: OrderCancelled
```

Каждый сервис слушает события и публикует свои. Компенсация - тоже через события.

### Orchestration-based saga (с оркестратором)

```go
type OrderSaga struct {
    orderSvc   OrderService
    paymentSvc PaymentService
    stockSvc   StockService
}

func (s *OrderSaga) Execute(ctx context.Context, order Order) error {
    // Шаг 1
    if err := s.orderSvc.Reserve(ctx, order); err != nil {
        return err
    }

    // Шаг 2: если падает - компенсируем шаг 1
    if err := s.paymentSvc.Charge(ctx, order); err != nil {
        s.orderSvc.Cancel(ctx, order.ID) // компенсация
        return err
    }

    // Шаг 3: если падает - компенсируем шаги 1 и 2
    if err := s.stockSvc.Reserve(ctx, order); err != nil {
        s.paymentSvc.Refund(ctx, order.ID) // компенсация
        s.orderSvc.Cancel(ctx, order.ID)   // компенсация
        return err
    }

    return s.orderSvc.Confirm(ctx, order.ID)
}
```

Оркестратор проще отлаживать, но создаёт точку отказа. Хореография масштабируется лучше, но сложнее отследить весь поток.

---

## Рабочий пример

```bash
cd example
docker compose up -d
go run main.go
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `11-distributed/11.3-idempotency/tasks/`.

### Задание 1 - Идемпотентный эндпоинт

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/11-distributed/11.3-idempotency/tasks/task01/) реализуй эндпоинт `POST /transfers` для перевода денег. Операция должна быть идемпотентной через `Idempotency-Key` заголовок. Используй PostgreSQL для хранения ключей. Напиши тест: два запроса с одним ключом - деньги списываются один раз.

### Задание 2 - Orchestration Saga

В [`tasks/task02/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/11-distributed/11.3-idempotency/tasks/task02/) реализуй сагу для создания заказа: резервирование товара > списание денег > подтверждение заказа. Каждый шаг может упасть с вероятностью 20% (рандом). Реализуй корректные компенсации для каждого сценария отказа.
