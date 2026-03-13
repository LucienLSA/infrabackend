package menu

import (
	"aidoc-backend/internal/app"
	menuhandler "aidoc-backend/internal/transport/http/handler/v1/menu"

	"github.com/gin-gonic/gin"
)

type Module struct{ h *menuhandler.MenuHandler }

func newModule(ctx *app.Context) app.Module {
	h := menuhandler.NewMenuHandler()
	return &Module{h: h}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/menu")
	g.GET("/all", m.h.All)
}

func init() { app.RegisterFactory(newModule) }
