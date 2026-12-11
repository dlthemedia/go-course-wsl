# 11.4. Практическое задание

Построй систему обработки заказов с асинхронной коммуникацией между сервисами.

---

## Задание: e-commerce backend

### Архитектура

```mermaid
flowchart TD
    GW[API Gateway] --> OS & PS & NS
    OS["Order Service\nPostgreSQL"] -->|"Kafka: order.created"| PS
    PS["Payment Service"] -->|"Kafka: payment.processed/failed"| NS
    NS["Notification Service\nлогирует события"]
```

### Требования

1. **Order Service**: `POST /orders` создаёт заказ и публикует `order.created` в Kafka. Операция идемпотентна через `Idempotency-Key`.

2. **Payment Service**: консьюмер `order.created`. Списывает деньги (mock). Публикует `payment.processed` или `payment.failed`. При отказе - retry до 3 раз с backoff, затем DLQ.

3. **Notification Service**: консьюмер всех `payment.*` событий. Логирует уведомление клиенту.

4. **Кеш**: Order Service кеширует GET-запросы заказов в Redis. Инвалидация при изменении статуса.

5. **Production-ready**: graceful shutdown для каждого сервиса (в т.ч. корректное завершение Kafka consumer).

### Структура

```
tasks/task01/
├── cmd/
│   ├── order-service/
│   ├── payment-service/
│   └── notification-service/
├── internal/
│   ├── domain/
│   └── kafka/
├── docker-compose.yml    # Kafka, Redis, PostgreSQL
└── README.md
```

Готового скелета к этому заданию нет - создай структуру выше сам. За образец возьми скелет из главы 7 и урок 6.4.
