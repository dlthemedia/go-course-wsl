# Курс по Go (версия для Windows + WSL2)

Добро пожаловать! Это практический курс по языку программирования Go, адаптированный для пользователей Windows, которые работают в WSL2 (Ubuntu) и VS Code.

Здесь всё устроено просто: сначала читаешь объяснение, смотришь рабочий пример, потом делаешь задание сам.

Если у тебя Mac или Linux, главу `0` можно пропустить и сразу перейти к разделу [01-intro](01-intro/1.1-setup/).

---

## С чего начать

1. Перейди в главу **[0. Готовим компьютер](00-wsl-setup/)** и настрой окружение: WSL2, Ubuntu, Go, VS Code, Git, Docker.
2. Проверь, что всё работает: в корне репозитория выполни `go run .` — должно появиться `Hello, Go!`.
3. Дальше иди по разделам по порядку: читай `README.md` раздела, пробуй примеры, выполняй задания.

---

## Как устроен каждый раздел

Каждая тема — это папка с `README.md`: теория, примеры кода и вопросы для самопроверки. В конце многих тем есть блок **«Задания»** со ссылками на репозитории с задачами (стабы `main.go` с подсказками `// TODO:`).

Как работать:

1. Читаешь `README.md` раздела в этом репозитории.
2. Форкаешь нужный репозиторий с задачами, открываешь папку задания и решаешь.
3. Запускаешь локально в WSL:
   ```bash
   go run main.go
   ```
4. Отправляешь решение через Pull Request.

---

## Программа курса

### Глава 0 — Готовим компьютер (только Windows + WSL2)

| Тема | Папка |
|------|-------|
| Установка WSL2, Ubuntu, Go, VS Code, Git и Docker | [00-wsl-setup](00-wsl-setup/) |

### Раздел 1 — Среда и инструментарий

| Тема | Папка |
|------|-------|
| Инструменты Go, редактор, `go mod` и `go work` | [01-intro/1.1-setup](01-intro/1.1-setup/) |
| Работа с Git | [01-intro/1.5-git](01-intro/1.5-git/) |

### Раздел 2 — Основы языка

| Тема | Папка |
|------|-------|
| Переменные и типы данных | [02-basics/2.1-variables](02-basics/2.1-variables/) |
| Управляющие конструкции (циклы, условия) | [02-basics/2.2-control-flow](02-basics/2.2-control-flow/) |
| Коллекции: срезы и словари | [02-basics/2.3-collections](02-basics/2.3-collections/) |
| Функции, замыкания и `defer` | [02-basics/2.4-functions](02-basics/2.4-functions/) |
| Контекст: отмена и таймауты | [02-basics/2.5-context](02-basics/2.5-context/) |
| Ошибки: создание, обёртка и обработка | [02-basics/2.6-errors](02-basics/2.6-errors/) |
| ООП в Go: структуры, методы и интерфейсы | [02-basics/2.7-oop](02-basics/2.7-oop/) |

### Раздел 3 — Типы и абстракции

| Тема | Папка |
|------|-------|
| Структуры и композиция | [03-types/3.1-structs](03-types/3.1-structs/) |
| Методы и указатели | [03-types/3.2-methods](03-types/3.2-methods/) |
| Интерфейсы | [03-types/3.3-interfaces](03-types/3.3-interfaces/) |
| Обработка ошибок | [03-types/3.4-errors](03-types/3.4-errors/) |
| Дженерики | [03-types/3.5-generics](03-types/3.5-generics/) |

### Раздел 4 — Параллельная работа

| Тема | Папка |
|------|-------|
| Горутины: запуск и управление | [04-concurrency/4.1-goroutines](04-concurrency/4.1-goroutines/) |
| Каналы: передача данных между горутинами | [04-concurrency/4.2-channels](04-concurrency/4.2-channels/) |
| Синхронизация: Mutex, Once, ErrGroup, Pool | [04-concurrency/4.3-sync](04-concurrency/4.3-sync/) |
| Итераторы (Go 1.23+) | [04-concurrency/4.4-iterators](04-concurrency/4.4-iterators/) |
| Context в конкурентном коде | [04-concurrency/4.5-context](04-concurrency/4.5-context/) |
| Продвинутые паттерны конкурентности | [04-concurrency/4.6-patterns](04-concurrency/4.6-patterns/) |
| Тестирование конкурентного кода | [04-concurrency/4.7-testing](04-concurrency/4.7-testing/) |

### Раздел 5 — Инфраструктура: сервер и данные

| Тема | Папка |
|------|-------|
| HTTP-сервер: `net/http` и роутинг Go 1.22+ | [05-infrastructure/5.1-http-server](05-infrastructure/5.1-http-server/) |
| Middleware: цепочки, логирование, аутентификация | [05-infrastructure/5.2-middleware](05-infrastructure/5.2-middleware/) |
| Работа с данными: PostgreSQL + `pgx`, `sqlc` | [05-infrastructure/5.3-data](05-infrastructure/5.3-data/) |
| Observability: `slog`, Prometheus, OpenTelemetry | [05-infrastructure/5.4-observability](05-infrastructure/5.4-observability/) |
| Protobuf и gRPC: генерация кода | [05-infrastructure/5.5-grpc](05-infrastructure/5.5-grpc/) |
| Практика главы 5: сборка Token Service | [05-infrastructure/5.6-practice](05-infrastructure/5.6-practice/) |

### Раздел 6 — Архитектура

| Тема | Папка |
|------|-------|
| Стандартная структура Go-проекта | [06-architecture/6.1-project-layout](06-architecture/6.1-project-layout/) |
| Чистая архитектура и внедрение зависимостей | [06-architecture/6.2-clean-arch](06-architecture/6.2-clean-arch/) |
| Тестирование в Go | [06-architecture/6.3-testing](06-architecture/6.3-testing/) |
| Запуск на сервере: Docker и автоматизация | [06-architecture/6.4-deploy](06-architecture/6.4-deploy/) |

### Раздел 7 — Финальный проект

| Тема | Папка |
|------|-------|
| Сервис сокращения ссылок | [07-pet-project](07-pet-project/) |

### Раздел 8 — Подготовка к собеседованиям

| Тема | Папка |
|------|-------|
| Резюме и типичные вопросы | [08-legend](08-legend/) |

### Раздел 9 — Производительность (Senior)

| Тема | Папка |
|------|-------|
| Бенчмарки: измеряем скорость кода | [09-performance/9.1-benchmarks](09-performance/9.1-benchmarks/) |
| Профилирование: pprof и flame graphs | [09-performance/9.2-profiling](09-performance/9.2-profiling/) |
| Оптимизация памяти: меньше аллокаций | [09-performance/9.3-memory](09-performance/9.3-memory/) |
| Настройка сборщика мусора | [09-performance/9.4-gc](09-performance/9.4-gc/) |

### Раздел 10 — Production-ready сервис (Senior)

| Тема | Папка |
|------|-------|
| Graceful shutdown | [10-production/10.1-shutdown](10-production/10.1-shutdown/) |
| Конфигурация и секреты | [10-production/10.2-config](10-production/10.2-config/) |
| Health checks и readiness probes | [10-production/10.3-healthcheck](10-production/10.3-healthcheck/) |
| Rate limiting и circuit breaker | [10-production/10.4-ratelimit](10-production/10.4-ratelimit/) |
| Практическое задание | [10-production/10.5-project](10-production/10.5-project/) |

### Раздел 11 — Распределённые системы (Senior)

| Тема | Папка |
|------|-------|
| Брокеры сообщений: Kafka и NATS | [11-distributed/11.1-messaging](11-distributed/11.1-messaging/) |
| Кеширование: Redis | [11-distributed/11.2-caching](11-distributed/11.2-caching/) |
| Идемпотентность и распределённые транзакции | [11-distributed/11.3-idempotency](11-distributed/11.3-idempotency/) |
| Практическое задание | [11-distributed/11.4-project](11-distributed/11.4-project/) |

### Раздел 12 — Внутренности Go (Senior)

| Тема | Папка |
|------|-------|
| Модель памяти Go | [12-internals/12.1-memory-model](12-internals/12.1-memory-model/) |
| Планировщик горутин: M:N threading | [12-internals/12.2-scheduler](12-internals/12.2-scheduler/) |
| Рефлексия: reflect и interface{} под капотом | [12-internals/12.3-reflection](12-internals/12.3-reflection/) |
| Кодогенерация: go generate, stringer, mockgen | [12-internals/12.4-codegen](12-internals/12.4-codegen/) |
| Пакет unsafe | [12-internals/12.5-unsafe](12-internals/12.5-unsafe/) |

---

## Репозитории с задачами

Каждый репозиторий — отдельный набор задач по теме. Делай форк, решай, отправляй Pull Request.

| Репозиторий | Тема | Раздел курса |
|-------------|------|-------------|
| [go-course-tasks](https://github.com/Go-Courses-Tasks/go-course-tasks) | Основные задачи курса | Разделы 1–6 |
| [go-course-tasks-closures](https://github.com/Go-Courses-Tasks/go-course-tasks-closures) | Замыкания и функции высшего порядка | [2.4-functions](02-basics/2.4-functions/) |
| [go-course-tasks-context](https://github.com/Go-Courses-Tasks/go-course-tasks-context) | Контекст: отмена, таймауты, значения | [2.5-context](02-basics/2.5-context/) |
| [go-course-tasks-errors](https://github.com/Go-Courses-Tasks/go-course-tasks-errors) | Обработка ошибок, wrapping, sentinel | [2.6-errors](02-basics/2.6-errors/) |
| [go-course-tasks-concurrency](https://github.com/Go-Courses-Tasks/go-course-tasks-concurrency) | Задачи по конкурентности (channels, sync, patterns) | [04-concurrency](04-concurrency/) |
| [go-course-tasks-postgres](https://github.com/Go-Courses-Tasks/go-course-tasks-postgres) | PostgreSQL: транзакции, изоляция, индексы | [05-infrastructure](05-infrastructure/) |
| [go-course-tasks-redis](https://github.com/Go-Courses-Tasks/go-course-tasks-redis) | Redis: базовые команды, структуры данных, кеширование, Pub/Sub, Sentinel | [11-distributed/11.2-caching](11-distributed/11.2-caching/) |
| [go-course-tasks-kafka](https://github.com/Go-Courses-Tasks/go-course-tasks-kafka) | Kafka: продюсеры, консьюмеры, consumer groups | [11-distributed/11.1-messaging](11-distributed/11.1-messaging/) |
| [go-course-tasks-senior](https://github.com/Go-Courses-Tasks/go-course-tasks-senior) | Задания к главам 9-12 | [09-performance](09-performance/) - [12-internals](12-internals/) |

---

## Что нужно для старта

- Windows 10/11 с WSL2 и Ubuntu (инструкции — в главе [00-wsl-setup](00-wsl-setup/))
- Go версии 1.23 или новее
- VS Code с расширениями WSL и Go
- Docker Desktop

Проверь, что Go установлен правильно (в терминале Ubuntu):

```bash
go version
# Должно показать: go version go1.23 или новее (например, go1.27.5 linux/amd64)
```

Если видишь версию — всё готово. Начинай с главы 0, затем иди по разделам по порядку.