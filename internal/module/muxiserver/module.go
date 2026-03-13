package muxiserver

import (
	"aidoc-backend/internal/app"
	svc "aidoc-backend/internal/service/muxi/server"
	h "aidoc-backend/internal/transport/http/handler/v1/muxiserver"

	"github.com/gin-gonic/gin"
)

// Module 木犀服务器模块定义。
type Module struct{ handler *h.MuxiServerHandler }

// newModule 构建木犀服务器模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	s := svc.NewService(ctx.DB, ctx.Config.SSH)
	handler := h.NewMuxiServerHandler(s)
	return &Module{handler: handler}
}

// Register 挂载木犀服务器路由（分段命名：/muxi/server）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/muxi/server")
	g.GET("", m.handler.List)
	g.GET("/stats", m.handler.Stats)
	g.POST("/refresh", m.handler.Refresh)
	g.GET("/:server_id/details", m.handler.Detail)
	g.POST("/init", m.handler.Init)
	g.GET("/refresh/stream", m.handler.RefreshStream)
}

func init() { app.RegisterFactory(newModule) }
