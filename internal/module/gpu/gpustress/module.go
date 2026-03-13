package gpustress

import (
	"aidoc-backend/internal/app"
	cpuRepo "aidoc-backend/internal/repo/cpu"
	svc "aidoc-backend/internal/service/gpu/gpustress"
	tasksvc "aidoc-backend/internal/service/tasks"
	h "aidoc-backend/internal/transport/http/handler/v1/gpu/gpustress"

	"github.com/gin-gonic/gin"
)

// Module GPU 压测模块定义。
type Module struct{ handler *h.GPUStressHandler }

// newModule 构建 GPU 压测模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	s := svc.NewService(taskService, ctx.Config.SSH, cpuRepo.NewRepository(ctx.DB.DB()))
	handler := h.NewGPUStressHandler(s)
	return &Module{handler: handler}
}

// Register 挂载 GPU 压测路由（分段命名：/gpu/stress）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/gpu/stress")
	g.POST("/test", m.handler.Start)
	g.GET("/test/:test_id", m.handler.Detail)
	g.DELETE("/test/:test_id", m.handler.Cancel)
	g.GET("/tests", m.handler.List)
	g.GET("/status", m.handler.Status)
	g.GET("/servers", m.handler.Servers)
	g.GET("/logs/:test_id", m.handler.Logs)
	g.GET("/test-types", m.handler.TestTypes)
}

func init() { app.RegisterFactory(newModule) }
