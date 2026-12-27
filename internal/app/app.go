package app

import (
	"context"
	"flag"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/config"
	"github.com/leonid6372/docs-service/internal/domains/documents"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/domains/users"
	"github.com/leonid6372/docs-service/internal/http"
	"github.com/leonid6372/docs-service/internal/http/handlers"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
	"github.com/leonid6372/docs-service/internal/repositories/s3"
	"github.com/leonid6372/docs-service/pkg/goosemigrate"
	"github.com/leonid6372/docs-service/pkg/log"
	"github.com/leonid6372/docs-service/pkg/lrucache"
	"github.com/leonid6372/docs-service/pkg/minio"
)

type App struct {
	server       *http.Server
	postgresPool *pgxpool.Pool
}

func Initialize(ctx context.Context) *App {
	log.Info("app initializing...")

	var configPath string

	flag.StringVar(&configPath, "config", "config.yaml", "docs-service config path")
	flag.Parse()

	cfg := config.GetConfig(configPath)

	postgresCfg, err := pgxpool.ParseConfig(cfg.GetPostgresURL())
	if err != nil {
		log.Fatal("postgres config parse failed", zap.Error(err))
	}
	postgresCfg.ConnConfig.RuntimeParams["statement_timeout"] = cfg.Postgres.StatementTimeout
	postgresCfg.ConnConfig.RuntimeParams["lock_timeout"] = cfg.Postgres.LockTimeout
	postgresCfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = cfg.Postgres.IdleInTxSessionTimeout

	postgresPool, err := pgxpool.NewWithConfig(ctx, postgresCfg)
	if err != nil {
		log.Fatal("postgres init failed", zap.Error(err))
	}

	if err := goosemigrate.NewMigrator(cfg.GetPostgresURL(), "migrations", cfg.Postgres.Schema).
		Up(); err != nil {
		log.Fatal("migrations up failed", zap.Error(err))
	}

	cache, err := lrucache.NewLRUCache(cfg.App.CacheSize)
	if err != nil {
		log.Fatal("cache init failed", zap.Error(err))
	}

	usersRepo := postgres.NewUsersRepo(postgresPool)
	sessionsRepo := postgres.NewSessionsRepo(postgresPool)
	documentsRepo := postgres.NewDocumentsRepo(postgresPool, cache)

	minio, err := minio.NewS3(cfg.MinIO)
	if err != nil {
		log.Fatal("minio init failed", zap.Error(err))
	}

	documentsStore := s3.NewDocumentsStore(minio)

	usersService := users.NewService(usersRepo)
	sessionsService := sessions.NewService(cfg.App.AdminToken, cfg.App.TokenTTL, sessionsRepo)
	documentsService := documents.NewService(documentsRepo, documentsStore)

	handlers := handlers.NewHandlers(usersService, sessionsService, documentsService)

	server := http.NewServer(ctx, fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port), sessionsService, handlers)

	return &App{
		server:       server,
		postgresPool: postgresPool,
	}
}

func (a *App) Start(ctx context.Context) {
	log.Info("app starting...")

	if err := a.server.Start(); err != nil {
		log.Fatal("failed to start http server", zap.Error(err))
	}
	log.Info("(1/1) http server started")
}

func (a *App) Stop() {
	log.Info("app stopping...")

	if err := a.server.Stop(); err != nil {
		log.Fatal("failed to stop http server", zap.Error(err))
	}
	log.Info("(1/2) http server stopped")

	a.postgresPool.Close()
	log.Info("(2/2) postgres stopped")
}
