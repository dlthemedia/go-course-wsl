// Package cache - кеш ссылок в Redis.
//
// TODO: реализуй работу с Redis. Сервис ждёт от кеша два метода:
//   - Get(ctx context.Context, code string) (domain.Link, error) - вернуть ссылку из кеша
//   - Set(ctx context.Context, code string, link domain.Link, ttl time.Duration) error - сохранить ссылку на время ttl
//
// Создай структуру RedisCache с полем client *redis.Client и конструктор
// NewRedis(redisURL string) (*RedisCache, error): адрес разбирается через redis.ParseURL,
// связь проверяется через Ping.
//
// Клиент: go get github.com/redis/go-redis/v9
//
// Если кода в кеше нет, Get возвращает ошибку - сервис в этом случае читает из PostgreSQL.
package cache
