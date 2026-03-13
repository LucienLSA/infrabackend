package softwarerepo

import (
	"aidoc-backend/internal/app"
	svc "aidoc-backend/internal/service/software/softwarerepo"
	handler "aidoc-backend/internal/transport/http/handler/v1/software/softwarerepo"

	"github.com/gin-gonic/gin"
)

// Module 软件仓库模块定义。
type Module struct{ h *handler.Handler }

// newModule 构建软件仓库模块工厂与依赖。
func newModule(ctx *app.Context) app.Module {
	s := svc.NewService(ctx.DB)
	h := handler.NewHandler(s)
	return &Module{h: h}
}

// Register 挂载软件仓库路由。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/software/repo")
	g.GET("/packages", m.h.List)
	g.POST("/packages", m.h.Register)
	g.PUT("/packages/:id", m.h.Update)
	g.DELETE("/packages/:id", m.h.Delete)
}

func init() { app.RegisterFactory(newModule) }
