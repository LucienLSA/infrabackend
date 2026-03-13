package gpuserver

import (
	"aidoc-backend/internal/app"
	gpusvc "aidoc-backend/internal/service/gpu/gpuserver"
	handler "aidoc-backend/internal/transport/http/handler/v1/gpu/gpuserver"

	"github.com/gin-gonic/gin"
)

// Module GPU 服务器模块定义。
type Module struct{ h *handler.GPUHandler }

// newModule 构建 GPU 服务器模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	svc := gpusvc.NewService(ctx.DB, ctx.Config.SSH)
	h := handler.NewGPUHandler(svc)
	return &Module{h: h}
}

// Register 挂载 GPU 服务器路由（分段命名：/gpu/server）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/gpu/server")
	g.GET("", m.h.List)
	g.POST("/refresh", m.h.Refresh)
	g.GET("/stats", m.h.Stats)
	g.GET("/:id/details", m.h.Details)
	g.POST("/init", m.h.Init)
	g.GET("/refresh/stream", m.h.RefreshStream)
}

func init() { app.RegisterFactory(newModule) }
