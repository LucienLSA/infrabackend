package tasks

import (
	"aidoc-backend/internal/app"
	svctasks "aidoc-backend/internal/service/tasks"
	handlertasks "aidoc-backend/internal/transport/http/handler/v1/tasks"

	"github.com/gin-gonic/gin"
)

type Module struct{ h *handlertasks.Handler }

func newModule(ctx *app.Context) app.Module {
	svc := svctasks.NewService(ctx.DB, ctx.Config.SSH)
	h := handlertasks.NewHandler(svc)
	return &Module{h: h}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/tasks")
	g.GET("/ws", m.h.Stream)
	g.POST("/start", m.h.Start)
	g.GET("", m.h.List)
	g.GET("/:task_id", m.h.Get)
	g.DELETE("/:task_id", m.h.Cancel)
	g.DELETE("/:task_id/hard_delete", m.h.HardDelete)
	g.POST("/:task_id/retry", m.h.Retry)
	g.GET("/:task_id/targets", m.h.TargetsList)
	g.GET("/:task_id/targets/:server_ip", m.h.TargetGet)
	g.DELETE("/:task_id/targets/:server_ip", m.h.TargetDelete)
	g.GET("/:task_id/logs", m.h.LogsByTask)
	g.GET("/:task_id/logs/:server_ip", m.h.LogsByTaskAndIP)
	g.GET("/templates", m.h.Templates)
}

func init() { app.RegisterFactory(newModule) }
