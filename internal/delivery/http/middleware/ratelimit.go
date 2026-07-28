package middleware //ratelimit.go

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter — интерфейс над Redis-клиентом, а не прямая зависимость от
// *redis.Client. Так middleware мокается в тестах без реального Redis.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

type redisRateLimiter struct {
	client *redis.Client
}

func NewRedisRateLimiter(client *redis.Client) RateLimiter {
	return &redisRateLimiter{client: client}
}

// INCR и EXPIRE выполняются атомарно одной командой EVAL — без этого
// между INCR и отдельным EXPIRE возможна гонка: если процесс упадёт
// между ними, ключ останется в Redis без TTL навечно.
var allowScript = redis.NewScript(`
	local current = redis.call("INCR", KEYS[1])
	if current == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end
	return current
`)

// Allow реализует fixed-window rate limiting через Lua-скрипт.
func (l *redisRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	windowSeconds := int(window.Seconds())
	if windowSeconds < 1 {
		windowSeconds = 1
	}

	result, err := allowScript.Run(ctx, l.client, []string{key}, windowSeconds).Result()
	if err != nil {
		return false, fmt.Errorf("rate limiter: redis eval failed: %w", err)
	}

	count, ok := result.(int64)
	if !ok {
		return false, errors.New("rate limiter: unexpected redis response type")
	}

	return count <= int64(limit), nil
}

// RateLimit — middleware для авторизованных роутов. Лимитирует по AgencyID
// из контекста (требует, чтобы Auth() middleware уже отработал раньше в цепочке).
func RateLimit(limiter RateLimiter, rps int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			agencyID, err := GetAgencyIDFromContext(r.Context())
			if err != nil {
				responseError(w, http.StatusUnauthorized, errors.New("agency id not found in context"))
				return
			}

			key := fmt.Sprintf("ratelimit:agency:%s", agencyID)
			allowed, err := limiter.Allow(r.Context(), key, rps, window)
			if err != nil {
				// Fail-open: если Redis недоступен, пропускаем запрос, а не роняем API.
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				w.Header().Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
				responseError(w, http.StatusTooManyRequests, errors.New("rate limit exceeded"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// clientIP извлекает IP клиента, учитывая возможный прокси (X-Forwarded-For).
func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return fwd
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RateLimitByIP — middleware для НЕавторизованных роутов (login/register),
// где AgencyID в контексте ещё нет.
func RateLimitByIP(limiter RateLimiter, rps int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)

			key := fmt.Sprintf("ratelimit:ip:%s", ip)
			allowed, err := limiter.Allow(r.Context(), key, rps, window)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				w.Header().Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
				responseError(w, http.StatusTooManyRequests, errors.New("rate limit exceeded"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
