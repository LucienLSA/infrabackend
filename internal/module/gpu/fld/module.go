package fld

import (
	"aidoc-backend/internal/app"
	"aidoc-backend/internal/service/gpu/fld"
	tasksvc "aidoc-backend/internal/service/tasks"
	handler "aidoc-backend/internal/transport/http/handler/v1/gpu/fld"
	"github.com/gin-gonic/gin"
)

// Module FLD 模块定义。
type Module struct{ h *handler.Handler }

// newModule 构建 FLD 模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	svc := fld.NewService(taskService, ctx.Config.SSH)
	return &Module{h: handler.NewHandler(svc, ctx.Config.SSH)}
}

// Register 挂载 FLD 路由（分段命名：/gpu/fld）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/gpu/fld")
	g.POST("/test/start", m.h.Start)
	g.GET("/test/:id", m.h.Get)
	g.GET("/test", m.h.List)
	g.POST("/test/:id/cancel", m.h.Cancel)
	g.GET("/status", m.h.Status)
	g.GET("/ws/:id", m.h.WS)
}

func init() { app.RegisterFactory(newModule) }
