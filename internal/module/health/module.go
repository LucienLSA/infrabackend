package health

import (
	"aidoc-backend/internal/app"
	healthsvc "aidoc-backend/internal/service/health"
	healthhandler "aidoc-backend/internal/transport/http/handler/v1/health"

	"github.com/gin-gonic/gin"
)

type Module struct{ h *healthhandler.HealthHandler }

func newModule(ctx *app.Context) app.Module {
	svc := healthsvc.NewService(ctx.Config, ctx.DB)
	h := healthhandler.NewHealthHandler(svc)
	return &Module{h: h}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	engine.GET("/", m.h.Root)
	api.GET("/status", m.h.Status)
}

func init() { app.RegisterFactory(newModule) }
