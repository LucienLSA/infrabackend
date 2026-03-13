package storageserver

import (
	"aidoc-backend/internal/app"
	storagesvc "aidoc-backend/internal/service/storage/server"
	handler "aidoc-backend/internal/transport/http/handler/v1/storageserver"

	"github.com/gin-gonic/gin"
)

// Module 存储服务器模块定义。
type Module struct{ h *handler.StorageHandler }

// newModule 构建存储服务器模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	svc := storagesvc.NewService(ctx.DB, ctx.Config.SSH)
	h := handler.NewStorageHandler(svc)
	return &Module{h: h}
}

// Register 挂载存储服务器路由（分段命名：/storage/server）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/storage/server")
	g.GET("", m.h.List)
	g.GET("/stats", m.h.Stats)
	g.GET("/:id/details", m.h.Details)
	g.POST("/refresh", m.h.Refresh)
	g.GET("/refresh/stream", m.h.RefreshStream)
}

func init() { app.RegisterFactory(newModule) }
