package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	"aidoc-backend/internal/pkg/logger"
	"aidoc-backend/internal/pkg/migrator"
	"aidoc-backend/internal/pkg/server"
	"aidoc-backend/internal/pkg/venusdb"
	_ "aidoc-backend/internal/repo/all"
	repoauth "aidoc-backend/internal/repo/auth"
	auth "aidoc-backend/internal/service/auth"
	httptransport "aidoc-backend/internal/transport/http"

	"go.uber.org/zap"
)

func main() {
	cfg := config.MustLoad(configPath())
	log, err := logger.Init(cfg.Log.Level, cfg.App.Env)
	if err != nil {
		panic(fmt.Errorf("初始化日志失败: %w", err))
	}
	defer func() {
		_ = log.Sync()
	}()

	dbClient, err := database.NewClient(cfg.Database)
	if err != nil {
		log.Fatal("初始化数据库失败", zap.Error(err))
	}
	defer func() {
		if closeErr := dbClient.Close(); closeErr != nil {
			log.Warn("关闭数据库连接失败", zap.Error(closeErr))
		}
	}()

	venusDBClient, err := venusdb.NewClient(cfg.VenusDatabase)
	switch {
	case errors.Is(err, venusdb.ErrMissingDSN):
		log.Warn("未配置 venusDatabase.dsn，拓扑校验将不可用")
	case err != nil:
		log.Warn("初始化拓扑数据源失败", zap.Error(err))
	}
	if venusDBClient != nil {
		defer func() {
			if closeErr := venusDBClient.Close(); closeErr != nil {
				log.Warn("关闭拓扑数据源失败", zap.Error(closeErr))
			}
		}()
	}

	appCtx := &app.Context{Config: cfg, DB: dbClient, VenusDB: venusDBClient, Log: log, Auth: authInit(dbClient, cfg)}
	if err := migrator.ApplyAll(dbClient.DB(), cfg); err != nil {
		log.Fatal("数据库迁移失败", zap.Error(err))
	}
	if err := repoauth.EnsureAdminSeed(dbClient.DB(), cfg); err != nil {
		log.Fatal("初始化管理员失败", zap.Error(err))
	}
	// Router 统一在 transport/http 包内组装各模块，无需在 main 修改各模块
	router := httptransport.NewRouter(cfg, log, appCtx)
	httpServer := server.NewHTTPServer(cfg, router)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := httpServer.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("HTTP 服务启动失败", zap.Error(err))
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("HTTP 服务关闭异常", zap.Error(err))
	}
}

func authInit(db *database.Client, cfg *config.Config) *auth.Service {
	return auth.NewService(db, cfg)
}

// configPath 返回显式配置文件路径。
func configPath() string {
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}
	return ""
}
