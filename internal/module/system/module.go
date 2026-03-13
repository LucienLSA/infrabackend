package system

import (
	"aidoc-backend/internal/app"
	systemsrv "aidoc-backend/internal/service/system"
	systemhandler "aidoc-backend/internal/transport/http/handler/v1/system"

	"github.com/gin-gonic/gin"
)

type Module struct{ h *systemhandler.SystemHandler }

func newModule(ctx *app.Context) app.Module {
	svc := systemsrv.NewService(ctx.DB, ctx.Config)
	h := systemhandler.NewSystemHandler(svc)
	return &Module{h: h}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/system")
	g.GET("/status", m.h.Status)
	g.GET("/menu", m.h.Menu)
}

func init() { app.RegisterFactory(newModule) }
