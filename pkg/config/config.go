package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Mongo    MongoConfig
	MinIO    MinIOConfig
	JWT      JWTConfig
	Storage  StorageConfig
}

type AppConfig struct {
	Host string
	Port string
	Env  string
}

type PostgresConfig struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type MongoConfig struct {
	URI      string
	Database string
}

type MinIOConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	Bucket          string
}

type JWTConfig struct {
	AccessSecret      string
	RefreshSecret     string
	AccessExpiresIn   time.Duration
	RefreshExpiresIn  time.Duration
}

type StorageConfig struct {
	QuotaDefaultBytes int64
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// defaults
	viper.SetDefault("app.host", "0.0.0.0")
	viper.SetDefault("app.port", "8080")
	viper.SetDefault("app.env", "development")

	viper.SetDefault("postgres.max_open_conns", 25)
	viper.SetDefault("postgres.max_idle_conns", 5)
	viper.SetDefault("postgres.conn_max_lifetime", "15m")

	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)

	viper.SetDefault("mongo.database", "gocloud")

	viper.SetDefault("minio.use_ssl", false)
	viper.SetDefault("minio.bucket", "gocloud")

	viper.SetDefault("jwt.access_expires_in", "15m")
	viper.SetDefault("jwt.refresh_expires_in", "168h")

	viper.SetDefault("storage.quota_default_bytes", 5*1024*1024*1024) // 5 GB

	_ = viper.ReadInConfig()

	cfg := &Config{}

	cfg.App = AppConfig{
		Host: viper.GetString("app.host"),
		Port: viper.GetString("app.port"),
		Env:  viper.GetString("app.env"),
	}

	connLifetime, _ := time.ParseDuration(viper.GetString("postgres.conn_max_lifetime"))
	cfg.Postgres = PostgresConfig{
		DSN:             viper.GetString("postgres.dsn"),
		MaxOpenConns:    viper.GetInt("postgres.max_open_conns"),
		MaxIdleConns:    viper.GetInt("postgres.max_idle_conns"),
		ConnMaxLifetime: connLifetime,
	}

	cfg.Redis = RedisConfig{
		Addr:     viper.GetString("redis.addr"),
		Password: viper.GetString("redis.password"),
		DB:       viper.GetInt("redis.db"),
	}

	cfg.Mongo = MongoConfig{
		URI:      viper.GetString("mongo.uri"),
		Database: viper.GetString("mongo.database"),
	}

	cfg.MinIO = MinIOConfig{
		Endpoint:        viper.GetString("minio.endpoint"),
		AccessKeyID:     viper.GetString("minio.access_key_id"),
		SecretAccessKey: viper.GetString("minio.secret_access_key"),
		UseSSL:          viper.GetBool("minio.use_ssl"),
		Bucket:          viper.GetString("minio.bucket"),
	}

	accessExp, _ := time.ParseDuration(viper.GetString("jwt.access_expires_in"))
	refreshExp, _ := time.ParseDuration(viper.GetString("jwt.refresh_expires_in"))
	cfg.JWT = JWTConfig{
		AccessSecret:     viper.GetString("jwt.access_secret"),
		RefreshSecret:    viper.GetString("jwt.refresh_secret"),
		AccessExpiresIn:  accessExp,
		RefreshExpiresIn: refreshExp,
	}

	cfg.Storage = StorageConfig{
		QuotaDefaultBytes: viper.GetInt64("storage.quota_default_bytes"),
	}

	return cfg, nil
}
