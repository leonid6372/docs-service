package config

import (
	"fmt"
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App        App        `yaml:"app"`
	HTTPServer HTTPServer `yaml:"http_server"`
	Postgres   Postgres   `yaml:"postgres"`
	MinIO      MinIO      `yaml:"minio"`
	Kafka      Kafka      `yaml:"kafka"`
}

type App struct {
	AdminToken    string        `yaml:"admin_token"`
	TokenTTL      int           `yaml:"token_ttl"`
	CacheSize     int           `yaml:"cache_size"`
	UploadTimeout time.Duration `yaml:"upload_timeout"`
	MaxFileSize   int64         `yaml:"max_file_size"` // MB
}

type HTTPServer struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type Postgres struct {
	Host                   string        `yaml:"host"`
	Port                   int           `yaml:"port"`
	Schema                 string        `yaml:"schema"`
	Username               string        `yaml:"username"`
	Password               string        `yaml:"password"`
	Database               string        `yaml:"database"`
	MaxConnLifetime        time.Duration `yaml:"max_conn_lifetime"`
	MaxConnLifetimeJitter  time.Duration `yaml:"max_conn_lifetime_jitter"`
	StatementTimeout       string        `yaml:"statement_timeout"`                   // in milliseconds
	LockTimeout            string        `yaml:"lock_timeout"`                        // in milliseconds
	IdleInTxSessionTimeout string        `yaml:"idle_in_transaction_session_timeout"` // in milliseconds
}

func (c *Config) GetPostgresURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		c.Postgres.Username, c.Postgres.Password, c.Postgres.Host, c.Postgres.Port, c.Postgres.Database)
}

type MinIO struct {
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	Bucket    string `yaml:"bucket"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
}

type Kafka struct {
	Host   string   `yaml:"host"`
	Port   int      `yaml:"port"`
	Topics []string `yaml:"topics"`
}

func GetConfig(configPath string) *Config {
	if configPath == "" {
		log.Fatal("config path is required")
	}

	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatal(err.Error())
	}

	if cfg.App.AdminToken == "" || cfg.MinIO.AccessKey == "" || cfg.MinIO.SecretKey == "" {
		log.Fatal("admin token and MinIO credentials are required")
	}
	if cfg.App.TokenTTL <= 0 || cfg.App.UploadTimeout <= 0 || cfg.App.CacheSize <= 0 || cfg.App.MaxFileSize <= 0 {
		log.Fatal("token TTL, upload timeout, cache size and file size must be positive")
	}
	if cfg.Postgres.Schema == "" || cfg.HTTPServer.Port <= 0 || len(cfg.Kafka.Topics) == 0 {
		log.Fatal("PostgreSQL schema, HTTP port and Kafka topics are required")
	}
	return &cfg
}
