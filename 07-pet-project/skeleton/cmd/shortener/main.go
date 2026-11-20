package main

import (
	"fmt"
	"log"
	"net/http"

	// TODO: импортируй свои пакеты когда реализуешь их:
	// "github.com/yourname/shortener/internal/handler"
	// "github.com/yourname/shortener/internal/repository"
	// "github.com/yourname/shortener/internal/service"
	// "github.com/yourname/shortener/pkg/cache"
	// "github.com/yourname/shortener/pkg/config"
)

func main() {
	// TODO: загрузи конфиг
	// cfg := config.Load()

	// TODO: подключись к PostgreSQL
	// db, err := pgx.Connect(context.Background(), cfg.DatabaseURL)

	// TODO: подключись к Redis
	// rdb := cache.NewRedis(cfg.RedisURL)

	// TODO: собери слои зависимостей
	// repo := repository.NewLinkRepository(db)
	// svc := service.NewLinkService(repo, rdb)
	// h := handler.NewLinkHandler(svc)

	// TODO: зарегистрируй маршруты
	// http.HandleFunc("POST /shorten", h.Shorten)
	// http.HandleFunc("GET /{code}", h.Redirect)
	// http.HandleFunc("GET /stats/{code}", h.Stats)

	port := ":8080"
	fmt.Println("Сервис сокращения ссылок запущен на порту", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
