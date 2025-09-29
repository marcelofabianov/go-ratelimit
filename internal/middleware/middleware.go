package middleware

import (
	"net/http"
	"strings"

	"github.com/marcelofabianov/ratelimit/internal/config"
	"github.com/marcelofabianov/ratelimit/internal/limiter"
)

func RateLimiterMiddleware(limiter *limiter.RateLimiter, appConfig *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var identifier string
			var limitConfig config.LimitConfig

			token := r.Header.Get("API_KEY")

			if token != "" {
				if lc, ok := appConfig.TokenLimits[token]; ok {
					identifier = "token:" + token
					limitConfig = lc
				}
			}

			if identifier == "" {
				identifier = "ip:" + strings.Split(r.RemoteAddr, ":")[0]
				limitConfig = appConfig.IPLimit
			}

			allowed, _, err := limiter.Allow(identifier, limitConfig, appConfig.RateLimitWindow)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"message": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
