package http

import (
	"aidoc-backend/internal/app"
	_ "aidoc-backend/internal/module/auth"
	_ "aidoc-backend/internal/module/batchinstall"
	_ "aidoc-backend/internal/module/celery"
	_ "aidoc-backend/internal/module/connection"
	_ "aidoc-backend/internal/module/cpu/cpuserver"
	_ "aidoc-backend/internal/module/dcgm"
	_ "aidoc-backend/internal/module/envcheck"
	_ "aidoc-backend/internal/module/gpu/fld"
	_ "aidoc-backend/internal/module/gpu/gpuburn"
	_ "aidoc-backend/internal/module/gpu/gpuserver"
	_ "aidoc-backend/internal/module/gpu/gpustress"
	_ "aidoc-backend/internal/module/gpu/p2pbandwidth"
	_ "aidoc-backend/internal/module/harbor"
	_ "aidoc-backend/internal/module/health"
	_ "aidoc-backend/internal/module/menu"
	_ "aidoc-backend/internal/module/muxiserver"
	_ "aidoc-backend/internal/module/notify"
	_ "aidoc-backend/internal/module/scheduler"
	_ "aidoc-backend/internal/module/serverlist"
	_ "aidoc-backend/internal/module/software/softwareinstall"
	_ "aidoc-backend/internal/module/software/softwarerepo"
	_ "aidoc-backend/internal/module/ssh"
	_ "aidoc-backend/internal/module/storageserver"
	_ "aidoc-backend/internal/module/system"
	_ "aidoc-backend/internal/module/tasks"
	_ "aidoc-backend/internal/module/topology"
	_ "aidoc-backend/internal/module/ws"
	"aidoc-backend/internal/pkg/config"
	mwaccesslog "aidoc-backend/internal/pkg/middleware/accesslog"
	authmw "aidoc-backend/internal/pkg/middleware/auth"
	mwcors "aidoc-backend/internal/pkg/middleware/cors"
	mwrequestid "aidoc-backend/internal/pkg/middleware/requestid"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NewRouter 构建 Gin 引擎并注册公共中间件及基础路由。
func NewRouter(cfg *config.Config, log *zap.Logger, appCtx *app.Context) *gin.Engine {
	if cfg.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(mwrequestid.RequestID())
	router.Use(mwcors.CORS(cfg.HTTP.CORS))
	if log != nil {
		router.Use(mwaccesslog.AccessLogger(log))
	}
	api := router.Group("/api")
	v1 := api.Group("/v1")
	v1.Use(authmw.AuthChain(cfg, appCtx.Auth))
	// v1 模块装配：/api/v1 下注册模块路由
	// internal/app 模块工厂机制进行自注册
	for _, m := range app.Build(appCtx) {
		m.Register(router, v1, appCtx)
	}

	// 开发环境路由写入
	RegisterDevRouter(router, cfg)
	return router
}
