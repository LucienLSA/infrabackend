package p2pbandwidth

import (
	"aidoc-backend/internal/app"
	"aidoc-backend/internal/service/gpu/p2pbandwidth"
	tasksvc "aidoc-backend/internal/service/tasks"
	handler "aidoc-backend/internal/transport/http/handler/v1/gpu/p2pbandwidth"
	"github.com/gin-gonic/gin"
)

// Module P2P 带宽模块定义。
type Module struct{ h *handler.Handler }

// newModule 构建 P2P 带宽模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	svc := p2pbandwidth.NewService(taskService, ctx.Config.SSH)
	return &Module{h: handler.NewHandler(svc)}
}

// Register 挂载 P2P 路由（分段命名：/gpu/p2p）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/gpu/p2p")
	g.POST("/test/start", m.h.Start)
	g.GET("/test/:id", m.h.Get)
	g.GET("/test", m.h.List)
	g.POST("/test/:id/cancel", m.h.Cancel)
	g.GET("/status", m.h.Status)
}

func init() { app.RegisterFactory(newModule) }
