# 10.5. Практическое задание

Собери production-ready сервис с нуля, применив все паттерны раздела.

---

## Задание: сервис управления задачами

Реализуй HTTP API для управления задачами (`Task`). Требования:

### Функциональность
- `POST /tasks` - создать задачу
- `GET /tasks/{id}` - получить задачу
- `PUT /tasks/{id}/complete` - отметить выполненной
- `GET /tasks` - список всех задач

### Production-ready требования

1. **Конфигурация** - все параметры через переменные окружения с валидацией при старте
2. **Graceful shutdown** - при SIGTERM ждёт текущие запросы (до 30 секунд), закрывает БД
3. **Health checks** - `/healthz` и `/readyz` с проверкой соединения с БД
4. **Rate limiting** - не более 20 запросов в секунду на IP
5. **Readiness при shutdown** - перед остановкой возвращает 503 на `/readyz`

### Структура проекта

```
tasks/task01/
├── cmd/server/main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── service/
│   └── repository/
├── Dockerfile
└── docker-compose.yml
```

Открой [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.5-project/tasks/task01/). В шаблоне заготовлены `cmd/`, `internal/` и `go.mod` с TODO в каждом файле; `Dockerfile` и `docker-compose.yml` создай сам (образ - по уроку 6.4).
