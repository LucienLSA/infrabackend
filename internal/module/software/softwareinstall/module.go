package softwareinstall

import (
	"aidoc-backend/internal/app"
	svctasks "aidoc-backend/internal/service/tasks"
	h "aidoc-backend/internal/transport/http/handler/v1/software/softwareinstall"
	"github.com/gin-gonic/gin"
)

// Module 软件安装模块定义。
type Module struct{ handler *h.SoftwareInstallHandler }

// newModule 构建软件安装模块工厂与依赖装配。
func newModule(ctx *app.Context) app.Module {
	ts := svctasks.NewService(ctx.DB, ctx.Config.SSH)
	handler := h.NewSoftwareInstallHandler(ts)
	return &Module{handler: handler}
}

// Register 挂载软件安装模块路由（分段命名，无连字符）。
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/software/install")
	g.POST("/start", m.handler.Start)
	g.GET("/tasks", m.handler.Tasks)
	g.GET("/tasks/:task_id", m.handler.Task)
	g.DELETE("/tasks/:task_id", m.handler.Cancel)
	g.POST("/tasks/:task_id/retry", m.handler.Retry)
	g.GET("/templates", m.handler.Templates)
}

func init() { app.RegisterFactory(newModule) }
