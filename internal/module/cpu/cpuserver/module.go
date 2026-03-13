package cpuserver

import (
	"aidoc-backend/internal/app"
	cpusvc "aidoc-backend/internal/service/cpu/cpuserver"
	handler "aidoc-backend/internal/transport/http/handler/v1/cpu/cpuserver"

	"github.com/gin-gonic/gin"
)

// Module CPU 服务器模块定义。
type Module struct{ h *handler.CPUHandler }

// newModule 构建 CPU 服务器模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	svc := cpusvc.NewService(ctx.DB, ctx.Config.SSH)
	h := handler.NewCPUHandler(svc)
	return &Module{h: h}
}

// Register 挂载 CPU 服务器路由（分段命名：/cpu/server）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/cpu/server")
	g.GET("", m.h.List)
	g.GET("/stats", m.h.Stats)
	g.GET("/:id/details", m.h.Details)
	g.POST("/refresh", m.h.Refresh)
	g.POST("/test-connection", m.h.TestConnection)
	g.GET("/refresh/stream", m.h.RefreshStream)
}

func init() { app.RegisterFactory(newModule) }
