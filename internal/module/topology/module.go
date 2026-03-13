package topology

import (
	"aidoc-backend/internal/app"
	topologyrepo "aidoc-backend/internal/repo/topology"
	svc "aidoc-backend/internal/service/topology"
	h "aidoc-backend/internal/transport/http/handler/v1/topology"

	"github.com/gin-gonic/gin"
)

// Module 拓扑检查模块定义。
type Module struct{ handler *h.TopologyHandler }

// newModule 构建拓扑检查模块工厂。
func newModule(ctx *app.Context) app.Module {
	repo := topologyrepo.NewVenusRepository(ctx.VenusDB)
	handler := h.NewTopologyHandler(svc.NewService(repo))
	return &Module{handler: handler}
}

// Register 挂载拓扑检查路由（分段命名：/topology）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/topology")
	g.GET("/check", m.handler.Check)
}

func init() { app.RegisterFactory(newModule) }
