package notify

import (
	"aidoc-backend/internal/app"
	notifyrepo "aidoc-backend/internal/repo/notify"
	notifysvc "aidoc-backend/internal/service/notify"
	h "aidoc-backend/internal/transport/http/handler/v1/notify"
	"context"

	"github.com/gin-gonic/gin"
)

type Module struct{ handler *h.Handler }

func newModule(ctx *app.Context) app.Module {
	notifysvc.Init(&ctx.Config.Notifications)
	svc := notifysvc.Default()
	if svc != nil {
		svc.BindRepository(notifyrepo.NewRepository(ctx.DB.DB()))
		_ = ctx.DB.DB().AutoMigrate(&notifyrepo.NotificationRecipientModel{})
		to := ctx.Config.Notifications.Email.To
		if len(to) > 0 {
			for _, addr := range to {
				_ = svc.AddEmailRecipient(context.Background(), addr)
			}
		}
	}
	return &Module{handler: h.NewHandler()}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/notify")
	g.PUT("/webhook", m.handler.UpdateWebhook)
	g.PUT("/email/to", m.handler.UpdateEmailRecipients)
	g.POST("/email", m.handler.AddEmail)
	g.DELETE("/email", m.handler.RemoveEmail)
	g.GET("/email", m.handler.ListEmails)
	g.POST("/email/test", m.handler.TestEmail)
	g.POST("/feishu", m.handler.AddFeishu)
	g.DELETE("/feishu", m.handler.RemoveFeishu)
	g.GET("/feishu", m.handler.ListFeishu)
	g.POST("/dingtalk", m.handler.AddDingTalk)
	g.DELETE("/dingtalk", m.handler.RemoveDingTalk)
	g.GET("/dingtalk", m.handler.ListDingTalk)
}

func init() { app.RegisterFactory(newModule) }
