package serverlist

import (
	"aidoc-backend/internal/app"
	serverlistsvc "aidoc-backend/internal/service/serverlist"
	handler "aidoc-backend/internal/transport/http/handler/v1/serverlist"

	"github.com/gin-gonic/gin"
)

// Module 服务器清单模块定义。
type Module struct{ h *handler.ServerListHandler }

// newModule 构建服务器清单模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	svc := serverlistsvc.NewService(ctx.DB)
	h := handler.NewServerListHandler(svc)
	return &Module{h: h}
}

// Register 挂载服务器清单路由（分段命名：/server/list）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/server/list")
	g.GET("", m.h.List)
	g.GET("/stats", m.h.Stats)
}

func init() { app.RegisterFactory(newModule) }
