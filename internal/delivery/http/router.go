package httpserver

import (
	"goaconly/internal/delivery/http/handler"
	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/infrastructure/config"
	"net/http"

	usecaseAuth "goaconly/internal/usecase/auth"
)

type Dependencies struct {
	TargetHandler *handler.TargetHandler
	AuthHandler   *handler.AuthHandler
	JWTService    usecaseAuth.JWTService
	RateLimiter   middleware.RateLimiter
	RateLimit     config.RateLimitConfig
}

func NewRouter(deps Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	auth := middleware.Auth(deps.JWTService)
	authRateLimit := middleware.RateLimitByIP(deps.RateLimiter, deps.RateLimit.AuthRPS, deps.RateLimit.WindowLength)
	defaultRateLimit := middleware.RateLimit(deps.RateLimiter, deps.RateLimit.DefaultRPS, deps.RateLimit.WindowLength)

	// protected — общая цепочка для всех авторизованных роутов:
	// сначала Auth (кладёт AgencyID/Role в контекст), затем RateLimit
	// (уже может читать AgencyID из контекста, который положил Auth).
	protected := func(h http.HandlerFunc) http.Handler {
		return auth(defaultRateLimit(h))
	}

	// Публичные маршруты — без middleware
	mux.Handle("POST /api/v1/auth/register", authRateLimit(http.HandlerFunc(deps.AuthHandler.Register)))
	mux.Handle("POST /api/v1/auth/login", authRateLimit(http.HandlerFunc(deps.AuthHandler.Login)))
	mux.Handle("POST /api/v1/auth/refresh", authRateLimit(http.HandlerFunc(deps.AuthHandler.Refresh)))
	mux.Handle("POST /api/v1/auth/logout", authRateLimit(http.HandlerFunc(deps.AuthHandler.Logout)))
	// Защищённые маршруты — обёрнуты в Auth middleware
	mux.Handle("GET /api/v1/targets", protected(http.HandlerFunc(deps.TargetHandler.List)))
	mux.Handle("POST /api/v1/targets", protected(http.HandlerFunc(deps.TargetHandler.Create)))
	mux.Handle("GET /api/v1/targets/{id}", protected(http.HandlerFunc(deps.TargetHandler.GetByID)))
	mux.Handle("PUT /api/v1/targets/{id}", protected(http.HandlerFunc(deps.TargetHandler.Update)))
	mux.Handle("DELETE /api/v1/targets/{id}", protected(http.HandlerFunc(deps.TargetHandler.Delete)))

	return mux
}
