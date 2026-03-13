package gpuburn

import (
	"aidoc-backend/internal/app"
	svc "aidoc-backend/internal/service/gpu/gpuburn"
	tasksvc "aidoc-backend/internal/service/tasks"
	h "aidoc-backend/internal/transport/http/handler/v1/gpu/gpuburn"

	"github.com/gin-gonic/gin"
)

// Module GPU 烧机模块定义。
type Module struct{ handler *h.GPUBurnHandler }

// newModule 构建 GPU 烧机模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	s := svc.NewService(taskService, ctx.Config.SSH)
	handler := h.NewGPUBurnHandler(s)
	return &Module{handler: handler}
}

// Register 挂载 GPU 烧机路由（分段命名：/gpu/burn）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/gpu/burn")
	g.POST("/test", m.handler.Start)
	g.GET("/test/:test_id/status", m.handler.Status)
	g.GET("/test/:test_id/results", m.handler.Results)
	g.DELETE("/test/:test_id", m.handler.Cancel)
	g.GET("/tests", m.handler.List)
	g.POST("/servers/status", m.handler.ServersStatus)
	g.POST("/cleanup", m.handler.Cleanup)
	g.GET("/health", m.handler.Health)
}

func init() { app.RegisterFactory(newModule) }
