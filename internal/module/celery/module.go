package celery

import (
	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/celery"
	svc "aidoc-backend/internal/service/celery"
	h "aidoc-backend/internal/transport/http/handler/v1/celery"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Module 定义 Celery 模块
type Module struct {
	handler *h.CeleryHandler
	logger  *zap.Logger
}

func newModule(ctx *app.Context) app.Module {
	logger := ctx.Log

	// 从配置创建 Celery 客户端
	client, err := celery.NewClientFromConfig(ctx.Config.Celery)
	if err != nil {
		logger.Warn("创建 Celery 客户端失败，Celery 功能将不可用",
			zap.Error(err),
			zap.String("broker_url", ctx.Config.Celery.BrokerURL))
		// 返回一个空模块，handler 会处理 nil client 的情况
		return &Module{
			handler: h.NewCeleryHandler(svc.NewService(nil)),
			logger:  logger,
		}
	}

	logger.Info("Celery 客户端初始化成功",
		zap.String("broker_url", ctx.Config.Celery.BrokerURL),
		zap.String("backend_url", ctx.Config.Celery.BackendURL))

	// 创建业务逻辑层
	s := svc.NewService(client)

	// 创建 HTTP 处理层
	handler := h.NewCeleryHandler(s)

	return &Module{
		handler: handler,
		logger:  logger,
	}
}

// Register 注册 Celery 模块路由
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	// 注册 Celery 相关路由
	celeryGroup := api.Group("/celery")
	{
		celeryGroup.POST("/call", m.handler.CallTask)
		celeryGroup.POST("/call-async", m.handler.CallTaskAsync)
		celeryGroup.POST("/task-status", m.handler.GetTaskStatus)
		celeryGroup.POST("/revoke", m.handler.RevokeTask)
		celeryGroup.POST("/start", m.handler.StartWorker)
		celeryGroup.POST("/stop", m.handler.StopWorker)
		celeryGroup.GET("/status", m.handler.GetWorkerStatus)
	}
}

func init() { app.RegisterFactory(newModule) }
