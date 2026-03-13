package batchinstall

import (
	"aidoc-backend/internal/app"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	svc "aidoc-backend/internal/service/batchinstall"
	h "aidoc-backend/internal/transport/http/handler/v1/batchinstall"

	"github.com/gin-gonic/gin"
)

type Module struct{ handler *h.BatchInstallHandler }

func newModule(ctx *app.Context) app.Module {
	r := tasksrepo.NewRepository(ctx.DB.DB())
	s := svc.NewService(r)
	handler := h.NewBatchInstallHandler(s)
	return &Module{handler: handler}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/batch-install")
	g.GET("/templates", m.handler.Templates)
	g.GET("/services/status", m.handler.ServicesStatus)
	g.POST("/services/start", m.handler.StartServices)
	g.GET("/isos", m.handler.ISOList)
	g.POST("/upload-iso", m.handler.UploadISO)
	g.POST("/create-autoinstall", m.handler.CreateAutoinstall)
	g.POST("/start-batch-install", m.handler.StartBatchInstall)
	g.GET("/tasks", m.handler.Tasks)
	g.GET("/tasks/:task_id", m.handler.Task)
	g.DELETE("/tasks/:task_id", m.handler.CancelTask)
	g.GET("/logs/:task_id/:target_ip", m.handler.Logs)
	g.POST("/redfish/boot", m.handler.RedfishBoot)
	g.POST("/pxe/deploy", m.handler.PXEDeploy)
}

func init() { app.RegisterFactory(newModule) }
