package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpserver "goaconly/internal/delivery/http"
	"goaconly/internal/delivery/http/handler"
	"goaconly/internal/delivery/http/middleware"
	authinfra "goaconly/internal/infrastructure/auth"
	"goaconly/internal/infrastructure/cache"
	"goaconly/internal/infrastructure/config"
	"goaconly/internal/infrastructure/netclient"
	"goaconly/internal/infrastructure/security"
	"goaconly/internal/repository/postgres"
	"goaconly/internal/usecase"

	usercase "goaconly/internal/usecase"
	"goaconly/internal/worker"

	_ "embed"

	"github.com/getlantern/systray"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pkg/browser"
	"github.com/redis/go-redis/v9"
)

//go:embed assets/icon.ico
var trayIcon []byte

var shutdownCancel context.CancelFunc

func main() {
	systray.Run(onReady, onExit)
}
func retryUntil(logger *slog.Logger, name string, maxWait, interval time.Duration, fn func() error) error {
	deadline := time.Now().Add(maxWait)
	attempt := 0
	for {
		attempt++
		err := fn()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("giving up after %d attempts: %w", attempt, err)
		}
		logger.Warn(name+": not ready yet, retrying", "attempt", attempt, "error", err)
		time.Sleep(interval)
	}
}
func onReady() {
	systray.SetIcon(trayIcon)
	systray.SetTitle("Goaconly")
	systray.SetTooltip("Goaconly")

	mOpen := systray.AddMenuItem("Open", "Open in browser")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Exit", "Finish the job")

	logFile, err := os.OpenFile("goaconly.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("cannot open log file: %v", err)
	}
	logger := slog.New(slog.NewJSONHandler(logFile, nil))

	ctx := context.Background()

	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "error", err)
		systray.Quit()
		return
	}

	var redisClient *redis.Client
	err = retryUntil(logger, "redis", 60*time.Second, 2*time.Second, func() error {
		var er error
		redisClient, er = cache.NewRedisClient(ctx, cfg.Redis)
		return er
	})
	if err != nil {
		logger.Error("redis init failed after retries", "error", err)
		systray.Quit()
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	shutdownCancel = cancel

	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		logger.Error("db open failed", "error", err)
		systray.Quit()
		return
	}

	err = retryUntil(logger, "postgres", 60*time.Second, 2*time.Second, func() error {
		return db.PingContext(ctx)
	})
	if err != nil {
		logger.Error("db ping failed after retries", "error", err)
		systray.Quit()
		return
	}

	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)

	// Сборка HTTP-слоя: repository -> usecase -> handler -> router
	targetRepo := postgres.NewTargetRepo(db)
	targetUsecase := usercase.NewTargetUsecase(targetRepo)
	targetHandler := handler.NewTargetHandler(targetUsecase, logger)

	userRepo := postgres.NewUserRepo(db)
	agencyRepo := postgres.NewAgencyRepo(db)
	refreshTokenRepo := postgres.NewRefreshTokenRepo(db)
	hasher := security.NewBcryptHasher(10)
	jwtManager := authinfra.NewJWTManager(os.Getenv("JWT_SECRET"), 15*time.Minute)
	refreshTokenTTL := 30 * 24 * time.Hour

	authUsecase := usecase.NewAuthUsecase(userRepo, agencyRepo, refreshTokenRepo, hasher, jwtManager, refreshTokenTTL)
	authHandler := handler.NewAuthHandler(authUsecase)

	rateLimiter := middleware.NewRedisRateLimiter(redisClient)

	clientRepo := postgres.NewClientRepo(db)
	clientUsecase := usecase.NewClientUsecase(clientRepo)
	clientHandler := handler.NewClientHandler(clientUsecase)

	profileUsecase := usecase.NewProfileUsecase(userRepo, agencyRepo)
	profileHandler := handler.NewProfileHandler(profileUsecase)

	teamUsecase := usecase.NewTeamUsecase(userRepo, hasher)
	teamHandler := handler.NewTeamHandler(teamUsecase)

	router := httpserver.NewRouter(httpserver.Dependencies{
		TargetHandler:  targetHandler,
		ClientHandler:  clientHandler,
		AuthHandler:    authHandler,
		JWTService:     jwtManager,
		RateLimiter:    rateLimiter,
		RateLimit:      cfg.RateLimit,
		ProfileHandler: profileHandler,
		TeamHandler:    teamHandler,
	})
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	srv := httpserver.New(httpserver.Config{Addr: httpAddr}, router)

	// Сборка конвейера мониторинга: checker + worker pool + scheduler
	checkResultRepo := postgres.NewCheckResultRepo(db)

	checker := netclient.NewChecker(logger)

	uc := usercase.NewMonitoringUseCase(targetRepo, checkResultRepo, checker, nil, logger, db)

	pool := worker.NewPool(
		10, 50,
		uc.HandleCheckJob,
		logger,
	)
	uc.SetPool(pool)

	sched := usercase.NewScheduler(pool, checkResultRepo)

	// Загрузка активных целей из БД и постановка на расписание
	targets, err := targetRepo.GetAllActive(ctx)
	if err != nil {
		logger.Error("failed to load active targets", "error", err)
	}

	go sched.Run(ctx)

	for _, t := range targets {
		if err := sched.AddTarget(ctx, t); err != nil {
			logger.Warn("failed to add target to scheduler",
				"target_id", t.ID,
				"error", err,
			)
		}
	}

	pool.Start(ctx)

	// Тестовое обновление интервала (временно, для проверки динамического планировщика)
	time.AfterFunc(20*time.Second, func() {
		if err := sched.UpdateInterval(1, 1*time.Minute); err != nil {
			logger.Error("update interval failed", "error", err)
		}
		logger.Info("interval updated for target 1")
	})

	if err := uc.EnqueueAllTargets(ctx); err != nil {
		logger.Error("initial enqueue failed", "error", err)
	}

	// Запуск сервера
	go func() {
		logger.Info("starting HTTP server", "addr", httpAddr)
		if err := srv.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
		}
	}()

	localURL := "http://localhost" + httpAddr
	if err := browser.OpenURL(localURL); err != nil {
		logger.Warn("failed to auto-open browser", "error", err)
	}

	// Обработчики пунктов меню трея
	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				_ = browser.OpenURL(localURL)
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	// Ожидание сигнала завершения
	go func() {
		<-ctx.Done()
		logger.Info("shutdown signal received, waiting for workers...")
		pool.Wait()
		logger.Info("all workers done, goodbye")
		redisClient.Close()
		systray.Quit()
	}()
}

func onExit() {
	if shutdownCancel != nil {
		shutdownCancel()
	}
}
