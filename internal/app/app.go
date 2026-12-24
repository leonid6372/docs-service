package app

import (
	"context"
	"flag"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/config"
	"github.com/leonid6372/docs-service/pkg/goosemigrate"
	"github.com/leonid6372/docs-service/pkg/log"
)

type App struct {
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
	postgresCfg.MaxConnIdleTime = cfg.Postgres.MaxIdleTime

	postgresPool, err := pgxpool.NewWithConfig(ctx, postgresCfg)
	if err != nil {
		log.Fatal("postgres init failed", zap.Error(err))
	}

	if err := goosemigrate.NewMigrator(cfg.GetPostgresURL(), "migrations", cfg.Postgres.Schema).
		Up(); err != nil {
		log.Fatal("migrations up failed", zap.Error(err))
	}

	//notificationsRepo := postgres.NewNotificationsRepo(postgresPool)

	return &App{
		postgresPool: postgresPool,
	}
}

func (a *App) Start(ctx context.Context) {
	log.Info("app starting...")
}

func (a *App) Stop() {
	log.Info("app stopping...")
	a.postgresPool.Close()
}
