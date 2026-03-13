package dcgm

import (
	"aidoc-backend/internal/app"
	svc "aidoc-backend/internal/service/dcgm"
	tasksvc "aidoc-backend/internal/service/tasks"
	h "aidoc-backend/internal/transport/http/handler/v1/dcgm"

	"github.com/gin-gonic/gin"
)

type Module struct{ handler *h.DCGMHandler }

func newModule(ctx *app.Context) app.Module {
	taskService := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	s := svc.NewService(taskService, ctx.Config.SSH)
	handler := h.NewDCGMHandler(s)
	return &Module{handler: handler}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/dcgm")
	g.POST("/test", m.handler.Start)
	g.GET("/tests", m.handler.List)
	g.GET("/test/:test_id", m.handler.Detail)
	g.DELETE("/test/:test_id", m.handler.Cancel)
	g.GET("/test-types", m.handler.TestTypes)
	g.GET("/status", m.handler.Status)
	g.GET("/logs/:test_id", m.handler.Logs)
}

func init() { app.RegisterFactory(newModule) }
