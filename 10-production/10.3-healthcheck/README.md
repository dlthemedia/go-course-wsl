# 10.3. Health checks и readiness probes

Kubernetes не знает работает ли твой сервис. Он смотрит на два эндпоинта: liveness (жив ли процесс) и readiness (готов ли принимать трафик). Без них Kubernetes будет слать трафик на сервис, который ещё не поднялся или уже завис.

---

## Два разных эндпоинта

**Liveness probe** - "жив ли процесс?". Если `false` - Kubernetes перезапустит контейнер.
Сюда НЕ добавляй проверку базы данных: если БД временно недоступна, перезапуск сервиса не поможет.

**Readiness probe** - "готов ли принимать трафик?". Если `false` - Kubernetes убирает под из балансировщика, но не перезапускает.
Сюда добавляй: соединение с БД, прогрев кешей, наличие нужных зависимостей.

---

## Реализация

```go
type HealthChecker struct {
    db   *sql.DB
    cache *redis.Client
}

func (h *HealthChecker) RegisterRoutes(mux *http.ServeMux) {
    mux.HandleFunc("/healthz", h.liveness)    // liveness
    mux.HandleFunc("/readyz", h.readiness)    // readiness
}

// Liveness: просто проверяем что процесс отвечает
func (h *HealthChecker) liveness(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}

// Readiness: проверяем зависимости
func (h *HealthChecker) readiness(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel()

    checks := map[string]error{
        "database": h.db.PingContext(ctx),
        "cache":    h.cache.Ping(ctx).Err(),
    }

    failed := []string{}
    for name, err := range checks {
        if err != nil {
            failed = append(failed, name+": "+err.Error())
        }
    }

    if len(failed) > 0 {
        w.WriteHeader(http.StatusServiceUnavailable)
        json.NewEncoder(w).Encode(map[string]any{"status": "unhealthy", "failed": failed})
        return
    }

    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
```

---

## Конфиг в Kubernetes

```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 5   # подождать перед первой проверкой
  periodSeconds: 10         # проверять каждые 10 секунд
  failureThreshold: 3       # 3 провала подряд = перезапуск

readinessProbe:
  httpGet:
    path: /readyz
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 5
  failureThreshold: 2
```

---

## Startup probe: для медленно стартующих сервисов

Если сервис долго стартует (прогревает кеш, накатывает миграции) - liveness probe убьёт его раньше чем он успеет подняться. Для этого есть startup probe:

```yaml
startupProbe:
  httpGet:
    path: /healthz
    port: 8080
  failureThreshold: 30  # до 5 минут на старт (30 * 10s)
  periodSeconds: 10
```

Пока startup probe не прошёл - liveness и readiness не проверяются.

---

## Рабочий пример

```bash
cd example
go run main.go
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

---

## Задания

Шаблоны заданий лежат в отдельном репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `10-production/10.3-healthcheck/tasks/`.

### Задание 1 - Health checks для HTTP-сервиса

В [`tasks/task01/`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior/tree/main/10-production/10.3-healthcheck/tasks/task01/) есть сервис с БД. Добавь `/healthz` и `/readyz`. Readiness должна проверять соединение с БД с таймаутом 2 секунды.

### Задание 2 - Readiness во время shutdown

Расширь задание 10.1: при получении SIGTERM сервис должен сначала вернуть `503` на `/readyz` (Kubernetes уберёт его из балансировщика), подождать 5 секунд, и только потом начать graceful shutdown HTTP-сервера.
