package httpserver

import (
	"net/http"

	"goaconly/internal/delivery/http/handler"
	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/infrastructure/config"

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
	// сначала Auth (кладёт AgencyID/Role в контекст), затем RateLimit.
	protected := func(h http.HandlerFunc) http.Handler {
		return auth(defaultRateLimit(h))
	}

	// Публичные маршруты — rate-limit по IP
	mux.Handle("POST /api/v1/auth/register", authRateLimit(http.HandlerFunc(deps.AuthHandler.Register)))
	mux.Handle("POST /api/v1/auth/login", authRateLimit(http.HandlerFunc(deps.AuthHandler.Login)))
	mux.Handle("POST /api/v1/auth/refresh", authRateLimit(http.HandlerFunc(deps.AuthHandler.Refresh)))
	mux.Handle("POST /api/v1/auth/logout", authRateLimit(http.HandlerFunc(deps.AuthHandler.Logout)))
	// Защищённые маршруты — Auth + RateLimit(по AgencyID)
	mux.Handle("GET /api/v1/targets", protected(deps.TargetHandler.List))
	mux.Handle("POST /api/v1/targets", protected(deps.TargetHandler.Create))
	mux.Handle("GET /api/v1/targets/{id}", protected(deps.TargetHandler.GetByID))
	mux.Handle("PUT /api/v1/targets/{id}", protected(deps.TargetHandler.Update))
	mux.Handle("DELETE /api/v1/targets/{id}", protected(deps.TargetHandler.Delete))

	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", fs)

	return mux
}
