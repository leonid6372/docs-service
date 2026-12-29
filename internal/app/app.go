package app

import (
	"context"
	"flag"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/leonid6372/docs-service/internal/config"
	"github.com/leonid6372/docs-service/internal/domains/documents"
	"github.com/leonid6372/docs-service/internal/domains/scheduler"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/domains/users"
	"github.com/leonid6372/docs-service/internal/http"
	"github.com/leonid6372/docs-service/internal/http/handlers"
	"github.com/leonid6372/docs-service/internal/integrations/kafka"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
	"github.com/leonid6372/docs-service/internal/repositories/s3"
	"github.com/leonid6372/docs-service/pkg/goosemigrate"
	"github.com/leonid6372/docs-service/pkg/log"
	"github.com/leonid6372/docs-service/pkg/lrucache"
	"github.com/leonid6372/docs-service/pkg/minio"
)

type App struct {
	cancel       context.CancelFunc
	workers      sync.WaitGroup
	cfg          *config.Config
	server       *http.Server
	postgresPool *pgxpool.Pool
	producer     *kafka.AsyncProducer
	consumer     *kafka.Consumer
	scheduler    *scheduler.Scheduler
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
	postgresCfg.MaxConnLifetime = cfg.Postgres.MaxConnLifetime
	postgresCfg.MaxConnLifetimeJitter = cfg.Postgres.MaxConnLifetimeJitter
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

	usersRepo := postgres.NewUsersRepo(postgresPool)
	sessionsRepo := postgres.NewSessionsRepo(postgresPool)
	documentsRepo := postgres.NewDocumentsRepo(postgresPool)

	minio, err := minio.NewS3(&cfg.MinIO)
	if err != nil {
		log.Fatal("minio init failed", zap.Error(err))
	}

	filesRepo := s3.NewFilesRepo(minio, cfg.MinIO.Bucket)

	documentsCache, err := lrucache.NewLRUCache[string](cfg.App.CacheSize)
	if err != nil {
		log.Fatal("cache init failed", zap.Error(err))
	}
	listsCache, err := lrucache.NewLRUCache[int](cfg.App.CacheSize)
	if err != nil {
		log.Fatal("cache init failed", zap.Error(err))
	}

	kafkaBrokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	producer, err := kafka.NewKafkaAsyncProducer(ctx, kafkaBrokers)
	if err != nil {
		log.Fatal("kafka producer init failed", zap.Error(err))
	}
	consumer, err := kafka.NewKafkaConsumer(ctx, kafkaBrokers, documentsCache, listsCache)
	if err != nil {
		log.Fatal("kafka consumer init failed", zap.Error(err))
	}

	usersService := users.NewService(usersRepo)
	sessionsService := sessions.NewService(cfg.App.AdminToken, cfg.App.TokenTTL, sessionsRepo)
	documentsService := documents.NewService(cfg.App.MaxFileSize, usersRepo, documentsRepo, filesRepo, documentsCache, listsCache, producer)

	handlers := handlers.NewHandlers(usersService, sessionsService, documentsService)

	server := http.NewServer(ctx, fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port), sessionsService, handlers)

	cleanupLocker := postgres.NewCleanupLocker(postgresPool)
	scheduler := scheduler.NewScheduler(cfg.App.UploadTimeout, cleanupLocker, documentsRepo, filesRepo, documentsService.InvalidateLists)

	return &App{
		cfg:          cfg,
		server:       server,
		postgresPool: postgresPool,
		producer:     producer,
		consumer:     consumer,
		scheduler:    scheduler,
	}
}

func (a *App) Start(ctx context.Context) {
	log.Info("app starting...")
	ctx, a.cancel = context.WithCancel(ctx)

	go func() {
		log.Info("(1/4) http server started")
		if err := a.server.Start(); err != nil {
			log.Fatal("failed to start http server", zap.Error(err))
		}
	}()

	go func() {
		log.Info("(2/4) kafka consumer started")
		a.consumer.Start(
			ctx, a.cfg.Kafka.Topics, kafka.NewHandler(a.consumer.DocumentsCache, a.consumer.ListsCache),
		)
	}()

	go func() {
		log.Info("(3/4) kafka producer started")
		a.producer.Start()
	}()

	a.workers.Go(func() { a.scheduler.StartCleaning(ctx) })
	log.Info("(4/4) scheduler started")
}

func (a *App) Stop() {
	log.Info("app stopping...")
	a.cancel()

	if err := a.server.Stop(); err != nil {
		log.Fatal("failed to stop http server", zap.Error(err))
	}
	log.Info("(1/5) http server stopped")

	a.workers.Wait()
	log.Info("(2/5) scheduler stopped")

	if err := a.producer.Stop(); err != nil {
		log.Error("failed to stop kafka producer", zap.Error(err))
	}
	log.Info("(2/5) kafka producer stopped")

	if err := a.consumer.Stop(); err != nil {
		log.Error("failed to stop kafka consumer", zap.Error(err))
	}
	log.Info("(3/5) kafka consumer stopped")

	a.postgresPool.Close()
	log.Info("(4/5) postgres stopped")
}
