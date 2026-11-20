# 11.1. Брокеры сообщений: Kafka и NATS

Брокер сообщений - посредник между сервисами. Вместо прямых HTTP-вызовов сервис A кладёт сообщение в брокер, сервис B забирает его когда готов. Это развязывает сервисы: A не знает про B, не ждёт его ответа, не падает если B недоступен.

---

## Kafka: когда важна история событий

Kafka хранит сообщения в виде лога. Консьюмеры читают их в своём темпе и могут перечитать историю. Идеально для event sourcing, аудит-логов, ETL.

### Продюсер

```go
import "github.com/segmentio/kafka-go"

writer := &kafka.Writer{
    Addr:     kafka.TCP("localhost:9092"),
    Topic:    "orders",
    Balancer: &kafka.LeastBytes{},
}
defer writer.Close()

err := writer.WriteMessages(ctx,
    kafka.Message{
        Key:   []byte(order.ID),
        Value: mustMarshal(order),
    },
)
```

### Консьюмер с consumer group

```go
reader := kafka.NewReader(kafka.ReaderConfig{
    Brokers:  []string{"localhost:9092"},
    GroupID:  "payment-service",  // несколько инстансов делят партиции
    Topic:    "orders",
    MinBytes: 10e3,
    MaxBytes: 10e6,
})
defer reader.Close()

for {
    msg, err := reader.ReadMessage(ctx)
    if err != nil {
        break
    }

    if err := processOrder(msg.Value); err != nil {
        // Не коммитим оффсет - сообщение будет перечитано
        log.Printf("ошибка обработки: %v", err)
        continue
    }
    // Коммит происходит автоматически после ReadMessage
}
```

Consumer group - несколько инстансов сервиса читают разные партиции параллельно. Kafka гарантирует что одно сообщение получит ровно один инстанс в группе.

---

## NATS: когда нужна простота и скорость

NATS - лёгкий брокер. Не хранит сообщения (по умолчанию), но работает очень быстро. NATS JetStream добавляет персистентность.

```go
import "github.com/nats-io/nats.go"

nc, _ := nats.Connect("nats://localhost:4222")
defer nc.Close()

// Публикация
nc.Publish("orders.created", mustMarshal(order))

// Подписка (асинхронная)
nc.Subscribe("orders.created", func(msg *nats.Msg) {
    var order Order
    json.Unmarshal(msg.Data, &order)
    processOrder(order)
})

// Queue group - как consumer group в Kafka
nc.QueueSubscribe("orders.created", "payment-service", func(msg *nats.Msg) {
    // только один подписчик из группы получит сообщение
})
```

---

## Kafka vs NATS: когда что выбрать

| | Kafka | NATS |
|---|---|---|
| Хранение | Постоянное, настраиваемое | Только JetStream |
| Производительность | Высокая | Очень высокая |
| Гарантия доставки | At-least-once, exactly-once | At-most-once / At-least-once (JetStream) |
| Сложность | Высокая | Низкая |
| Когда | Event sourcing, big data, аудит | RPC, уведомления, real-time |

---

## Обработка ошибок: dead letter queue

Если сообщение не удалось обработать несколько раз - его нельзя потерять, но и нельзя блокировать очередь. Решение - Dead Letter Queue (DLQ):

```go
const maxRetries = 3

func processWithRetry(msg kafka.Message) error {
    retries := extractRetryCount(msg.Headers)

    if err := process(msg.Value); err != nil {
        if retries >= maxRetries {
            // Отправляем в DLQ для ручного разбора
            dlqWriter.WriteMessages(ctx, kafka.Message{
                Topic: "orders.dlq",
                Key:   msg.Key,
                Value: msg.Value,
            })
            return nil // коммитим оригинальное сообщение
        }
        // Отправляем обратно с увеличенным счётчиком
        return fmt.Errorf("попытка %d: %w", retries+1, err)
    }
    return nil
}
```

---

## Рабочий пример

```bash
cd example
docker compose up -d  # поднимает Kafka и NATS
go run main.go
```

---

## Задания

### Задание 1 - Producer/Consumer для заказов

В `tasks/task01/` реализуй: продюсер публикует события `OrderCreated` в Kafka, консьюмер их обрабатывает (пишет в лог). Используй consumer group из 2 инстансов. Убедись что каждое сообщение обрабатывается ровно один раз.

### Задание 2 - DLQ и retry

Добавь к заданию 1: обработчик иногда падает (рандомно). Реализуй retry до 3 раз с задержкой, при исчерпании - отправка в `orders.dlq`. Напиши консьюмер для DLQ который просто логирует "проблемные" сообщения.

---

## Kafka: архитектура визуально

```mermaid
flowchart LR
    P[Producer] -->|Produce| K

    subgraph K["Kafka Broker - orders topic"]
        P0["partition 0: [1][2][3]"]
        P1["partition 1: [4][5][6]"]
    end

    P0 --> CA["Consumer A\n(group-1)"]
    P1 --> CB["Consumer B\n(group-1)"]
    P0 & P1 --> AN["Analytics\n(group-2)"]
```

- **Consumer group**: каждое сообщение получает один консьюмер в группе
- **Разные group-id** > каждая группа видит все сообщения (броадкаст)

---

## 🏋️ Дополнительные задачи

**[go-course-tasks-kafka](https://github.com/Go-Courses-Tasks/go-course-tasks-kafka)** - задачи по Kafka:

```
Что внутри:
• Producer/Consumer с Sarama
• Consumer groups и offset management
• Exactly-once семантика
• DLQ и retry-логика
• Обработка partition rebalance
```
