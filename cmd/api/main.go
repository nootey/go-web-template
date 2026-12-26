package main

import (
	"context"
	"database/sql"
	"go-web-template/config"
	"go-web-template/internal/apperr"
	"go-web-template/internal/database"
	"go-web-template/internal/domains/auth"
	"go-web-template/internal/domains/user"
	"go-web-template/internal/health"
	"go-web-template/internal/mailer"
	"go-web-template/internal/sessions"
	"go-web-template/internal/store"
	"go-web-template/internal/tokens"
	"go-web-template/internal/worker"
	"go-web-template/pkg/logging"
	"go-web-template/pkg/telemetry"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	mWare "go-web-template/internal/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/joho/godotenv/autoload"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Handlers struct {
	Auth   *auth.AuthHandler
	User   *user.UserHandler
	Health *health.HealthHandler
}

func main() {
	if err := config.Load(); err != nil {
		panic("failed to load config: " + err.Error())
	}
	cfg := config.Get()

	logger := logging.InitLogger(cfg.App.Environment == "production", cfg.App.LogLevel)
	defer func() {
		_ = logger.Sync()
	}()
	logger = logger.Named("api")

	logger.Info("starting application",
		zap.String("environment", cfg.App.Environment),
		zap.String("port", cfg.Server.Port),
	)

	db, err := store.NewDB(cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			logger.Fatal("failed to close database connection", zap.Error(err))
		}
	}(db)
	logger.Info("database connected")

	rdb, err := store.NewRedis(cfg.Redis)
	if err != nil {
		logger.Fatal("failed to connect to redis", zap.Error(err))
	}
	defer func(rdb *redis.Client) {
		err := rdb.Close()
		if err != nil {
			logger.Error("failed to close redis connection", zap.Error(err))
		}
	}(rdb)
	logger.Info("redis connected")

	// Create SQLC queries instance
	queries := database.New(db)

	// Initialize auth middleware
	sessionStore := sessions.NewStore(rdb, cfg.Session)
	authMiddleware := mWare.NewAuthMiddleware(sessionStore, cfg, logger)

	// Initialize infrastructure
	tokenStore := tokens.NewStore(rdb, cfg.Token)
	mail := mailer.NewMailer(cfg.Mailer, logger)

	tel, err := telemetry.New()
	if err != nil {
		logger.Fatal("failed to initialize telemetry", zap.Error(err))
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tel.Shutdown(ctx); err != nil {
			logger.Error("failed to shutdown telemetry", zap.Error(err))
		}
	}()

	healthSvc, err := health.New(logger.Named("health"))
	if err != nil {
		logger.Fatal("failed to initialize health checks", zap.Error(err))
	}
	healthSvc.Add(health.NewDBChecker(db))
	healthSvc.Add(health.NewRedisChecker(rdb))

	// Initialize services
	userService := user.NewUserService(queries)
	authService := auth.NewAuthService(queries, tokenStore, mail, cfg)
	// Add more services as needed

	// Initialize handlers
	responder := apperr.NewResponder(logger)
	rbacMiddleware := mWare.NewRBACMiddleware(queries, responder)
	userHandler := user.NewUserHandler(userService, responder)
	authHandler := auth.NewAuthHandler(authService, authMiddleware, responder, logger)
	healthHandler := health.NewHealthHandler(healthSvc, responder)
	// Add more handlers as needed

	h := Handlers{
		Auth:   authHandler,
		User:   userHandler,
		Health: healthHandler,
	}

	r := setupRouter(cfg, &h, authMiddleware, rbacMiddleware, tel, logger)

	srv := &http.Server{
		Addr:         cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	supervisor := worker.NewSupervisor(logger)
	supervisor.Register(&httpService{srv: srv, logger: logger, shutdownTimeout: 10 * time.Second})
	supervisor.Register(healthSvc)

	if err := supervisor.Run(ctx); err != nil {
		logger.Fatal("supervisor exited with error", zap.Error(err))
	}
	logger.Info("shutdown complete")
}

func setupRouter(
	cfg *config.Config,
	h *Handlers,
	authMiddleware *mWare.AuthMiddleware,
	rbacMiddleware *mWare.RBACMiddleware,
	tel *telemetry.Telemetry,
	logger *zap.Logger,
) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(tel.HTTPMiddleware())
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Cors.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", h.Health.Report)

	r.Handle("/metrics", tel.MetricsHandler)

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Public routes
		r.Mount("/auth", h.Auth.Routes())

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.WebClientAuthentication)

			r.With(rbacMiddleware.RequireAll(mWare.ReadUsersPermission)).Mount("/users", h.User.Routes())
			// Mount more protected handlers as needed
		})
	})

	logger.Info("router configured")
	return r
}
