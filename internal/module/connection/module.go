package connection

import (
	"aidoc-backend/internal/app"
	sv "aidoc-backend/internal/service/connection"
	h "aidoc-backend/internal/transport/http/handler/v1/connection"

	"github.com/gin-gonic/gin"
)

// Module 连接关系模块定义。
type Module struct{ handler *h.Handler }

// newModule 构建连接关系模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	svc := sv.NewService(ctx.DB)
	handler := h.NewHandler(svc)
	return &Module{handler: handler}
}

// Register 挂载连接关系路由（分段命名：/connection/table）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/connection/table")
	g.POST("/upload", m.handler.Upload)
	g.GET("/connections", m.handler.Connections)
	g.GET("/stats", m.handler.Stats)
	g.DELETE("/clear", m.handler.Clear)
	g.GET("/export", m.handler.ExportConnections)
	g.GET("/devices", m.handler.Devices)
	g.GET("/devices/export", m.handler.ExportDevices)
	g.GET("/ports", m.handler.Ports)
	g.GET("/ports/export", m.handler.ExportPorts)
	g.GET("/cables", m.handler.Cables)
	g.GET("/cables/export", m.handler.ExportCables)
}

func init() { app.RegisterFactory(newModule) }
