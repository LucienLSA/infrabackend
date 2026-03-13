package ssh

import (
	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/celery"
	"aidoc-backend/internal/service/ssh"
	h "aidoc-backend/internal/transport/http/handler/v1/ssh"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Module 定义 SSH 模块
type Module struct {
	handler *h.SSHHandler
	logger  *zap.Logger
}

func newModule(ctx *app.Context) app.Module {
	logger := ctx.Log

	// 从配置创建 Celery 客户端
	client, err := celery.NewClientFromConfig(ctx.Config.Celery)
	if err != nil {
		logger.Warn("创建 Celery 客户端失败，SSH 功能将不可用",
			zap.Error(err),
			zap.String("broker_url", ctx.Config.Celery.BrokerURL))
		// 返回一个空模块，handler 会处理 nil client 的情况
		return &Module{
			handler: h.NewSSHHandler(ssh.NewService(nil)),
			logger:  logger,
		}
	} else {
		logger.Info("Celery 客户端初始化成功",
			zap.String("broker_url", ctx.Config.Celery.BrokerURL),
			zap.String("backend_url", ctx.Config.Celery.BackendURL))

		// 创建业务逻辑层
		s := ssh.NewService(client)

		// 创建 HTTP 处理层
		handler := h.NewSSHHandler(s)

		return &Module{
			handler: handler,
			logger:  logger,
		}
	}
}

// Register 注册 SSH 模块路由
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	// 注册 SSH 相关路由
	sshGroup := api.Group("/ssh")
	{
		sshGroup.POST("/task", m.handler.ExecuteSSH)
		sshGroup.GET("/task/:task_id", m.handler.QuerySSH)
		sshGroup.POST("/upload", m.handler.UploadFile)
		sshGroup.GET("/upload/:task_id", m.handler.QueryUpload)
	}
}

func init() { app.RegisterFactory(newModule) }
