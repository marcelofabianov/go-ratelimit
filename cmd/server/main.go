package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/marcelofabianov/ratelimit/internal/config"
	"github.com/marcelofabianov/ratelimit/internal/limiter"
	"github.com/marcelofabianov/ratelimit/internal/limiter/storage"
	"github.com/marcelofabianov/ratelimit/internal/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Falha ao carregar as configurações: %v", err)
	}

	redisStorage := storage.NewRedisStorage(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	rateLimiter := limiter.NewRateLimiter(redisStorage)

	rateLimiterMiddleware := middleware.RateLimiterMiddleware(rateLimiter, cfg)

	rootHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	})

	http.Handle("/", rateLimiterMiddleware(rootHandler))

	fmt.Printf("Servidor escutando na porta %s\n", cfg.HTTPPort)
	if err := http.ListenAndServe(":"+cfg.HTTPPort, nil); err != nil {
		log.Fatalf("Falha ao iniciar o servidor: %v", err)
	}
}
