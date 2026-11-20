package config

import "os"

// Config содержит все настройки сервиса.
// Значения читаются из переменных окружения.
type Config struct {
	Port        string // порт HTTP-сервера, например ":8080"
	DatabaseURL string // строка подключения к PostgreSQL
	RedisURL    string // адрес Redis
}

// Load читает конфигурацию из окружения с дефолтными значениями.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", ":8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/shortener?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
	}
}

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
