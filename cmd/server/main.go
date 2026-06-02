package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	deliveryhttp "github.com/zhak0nty/gocloud/internal/delivery/http"
	"github.com/zhak0nty/gocloud/internal/delivery/http/handler"
	"github.com/zhak0nty/gocloud/internal/infrastructure/mongo"
	"github.com/zhak0nty/gocloud/internal/infrastructure/postgres"
	infraredis "github.com/zhak0nty/gocloud/internal/infrastructure/redis"
	"github.com/zhak0nty/gocloud/internal/infrastructure/storage"
	"github.com/zhak0nty/gocloud/internal/usecase/auth"
	"github.com/zhak0nty/gocloud/internal/usecase/file"
	"github.com/zhak0nty/gocloud/internal/usecase/folder"
	"github.com/zhak0nty/gocloud/pkg/config"
	"github.com/zhak0nty/gocloud/pkg/logger"
	pkgjwt "github.com/zhak0nty/gocloud/pkg/jwt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.App.Env)

	// --- Infrastructure ---

	db, err := postgres.Connect(cfg.Postgres)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres connect")
	}

	rdb, err := infraredis.Connect(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("redis connect")
	}

	mongoDB, err := mongo.Connect(cfg.Mongo)
	if err != nil {
		log.Fatal().Err(err).Msg("mongo connect")
	}

	minioStorage, err := storage.NewMinIO(cfg.MinIO)
	if err != nil {
		log.Fatal().Err(err).Msg("minio connect")
	}

	// --- Repositories ---

	userRepo   := postgres.NewUserRepo(db)
	fileRepo   := postgres.NewFileRepo(db)
	folderRepo := postgres.NewFolderRepo(db)
	shareRepo  := postgres.NewShareRepo(db)
	auditRepo  := mongo.NewAuditRepo(mongoDB)
	tokenStore := infraredis.NewTokenStore(rdb)

	_ = shareRepo // used via share handlers (future)

	// --- JWT ---

	jwtMgr := pkgjwt.NewManager(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessExpiresIn,
		cfg.JWT.RefreshExpiresIn,
	)

	// --- Use Cases ---

	authUC   := auth.New(userRepo, tokenStore, auditRepo, jwtMgr, cfg.JWT, cfg.Storage)
	fileUC   := file.New(fileRepo, userRepo, minioStorage, auditRepo)
	folderUC := folder.New(folderRepo, fileRepo, auditRepo)

	// --- Handlers ---

	authHandler   := handler.NewAuthHandler(authUC)
	fileHandler   := handler.NewFileHandler(fileUC)
	folderHandler := handler.NewFolderHandler(folderUC)
	adminHandler  := handler.NewAdminHandler(auditRepo)

	// --- HTTP App ---

	app := deliveryhttp.NewApp(deliveryhttp.Deps{
		Auth:       authHandler,
		File:       fileHandler,
		Folder:     folderHandler,
		Admin:      adminHandler,
		JWTMgr:     jwtMgr,
		TokenStore: tokenStore,
	})

	// --- Graceful shutdown ---

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	addr := fmt.Sprintf("%s:%s", cfg.App.Host, cfg.App.Port)
	go func() {
		log.Info().Str("addr", addr).Msg("GoCloud starting")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-quit
	log.Info().Msg("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = app.ShutdownWithContext(ctx)

	sqlDB, _ := db.DB()
	_ = sqlDB.Close()
	_ = rdb.Close()
}
