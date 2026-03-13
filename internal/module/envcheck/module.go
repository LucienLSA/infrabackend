package envcheck

import (
	"aidoc-backend/internal/app"
	notifyrepo "aidoc-backend/internal/repo/notify"
	svc "aidoc-backend/internal/service/envcheck/server"
	notifysvc "aidoc-backend/internal/service/notify"
	tasksvc "aidoc-backend/internal/service/tasks"
	h "aidoc-backend/internal/transport/http/handler/v1/envcheck"

	"github.com/gin-gonic/gin"
)

// Module 环境检查模块定义。
type Module struct{ handler *h.EnvCheckHandler }

// newModule 构建环境检查模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	notifier := notifysvc.NewService(&ctx.Config.Notifications)
	notifier.BindRepository(notifyrepo.NewRepository(ctx.DB.DB()))
	s := svc.NewService(ctx.DB, ctx.Config.User.DefaultName, ctx.Config.SSH, taskService, notifier)
	handler := h.NewEnvCheckHandler(s)
	return &Module{handler: handler}
}

// Register 挂载环境检查路由（分段命名：/env-check）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
    g := api.Group("/env-check")
	g.GET("/servers", m.handler.Servers)
	g.GET("/servers/:server_id", m.handler.Detail)
	g.GET("/history", m.handler.History)
	g.GET("/stats", m.handler.Stats)
	g.GET("/excel-data", m.handler.ExcelData)
	g.GET("/deployment-progress", m.handler.DeploymentProgress)
	g.GET("/upload-history", m.handler.UploadHistory)
	g.GET("/alerts", m.handler.Alerts)
	g.GET("/config", m.handler.Configs)
	g.GET("/config/:config_id", m.handler.ConfigDetail)
	g.GET("/config/default/:server_type", m.handler.DefaultConfig)
	g.GET("/config/stats/summary", m.handler.ConfigSummary)
	g.POST("/config", m.handler.CreateConfig)
	g.PUT("/config/:config_id", m.handler.UpdateConfig)
	g.DELETE("/config/:config_id", m.handler.DeleteConfig)
	g.GET("/execution/summary/:server_id", m.handler.ExecutionSummary)
	g.POST("/batch-check", m.handler.BatchCheck)
	g.POST("/execute-check/:server_id", m.handler.ExecuteCheck)
	g.GET("/execution/results/:server_id", m.handler.ExecutionResults)
	g.GET("/execution/batch-summary", m.handler.ExecutionBatchSummary)
	g.GET("/tasks", m.handler.Tasks)
	g.GET("/tasks/:task_id", m.handler.TaskDetail)
	g.POST("/tasks", m.handler.CreateTask)
	g.POST("/refresh/:server_id", m.handler.RefreshServer)
	g.POST("/refresh-all", m.handler.RefreshAll)
	g.POST("/upload-lld", m.handler.UploadLLD)
	g.POST("/apply-parse-result", m.handler.ApplyParseResult)
}

func init() { app.RegisterFactory(newModule) }
