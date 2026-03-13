package notify

import (
	"aidoc-backend/internal/pkg/response"
	notifysvc "aidoc-backend/internal/service/notify"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

type testEmailRequest struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (h *Handler) TestEmail(ctx *gin.Context) {
	var req testEmailRequest
	_ = ctx.ShouldBindJSON(&req)
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	list, err := svc.ListEmailRecipients()
	if err != nil || len(list) == 0 {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "收件人为空")
		return
	}
	subject := req.Subject
	if subject == "" {
		subject = "告警通道测试"
	}
	body := req.Body
	if body == "" {
		body = "这是一封通道测试邮件"
	}
	if err := svc.SendEmail(subject, body); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "发送失败")
		return
	}
	response.Ok(ctx, gin.H{"subject": subject, "recipients": list})
}

type updateWebhookRequest struct {
	URL    string `json:"url" binding:"required"`
	Secret string `json:"secret"`
}

type updateEmailToRequest struct {
	To []string `json:"to" binding:"required"`
}

func (h *Handler) UpdateWebhook(ctx *gin.Context) {
	var req updateWebhookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	svc.UpdateWebhook(req.URL, req.Secret)
	response.Ok(ctx, gin.H{"url": req.URL})
}

func (h *Handler) UpdateEmailRecipients(ctx *gin.Context) {
	var req updateEmailToRequest
	if err := ctx.ShouldBindJSON(&req); err != nil || len(req.To) == 0 {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "收件人不能为空")
		return
	}
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	svc.UpdateEmailRecipients(req.To)
	for _, addr := range req.To {
		_ = svc.AddEmailRecipient(ctx, addr)
	}
	response.Ok(ctx, gin.H{"to": req.To})
}

type emailAddrRequest struct {
	Address string `json:"address" binding:"required"`
}

func (h *Handler) AddEmail(ctx *gin.Context) {
	var req emailAddrRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
		return
	}
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	if err := svc.AddEmailRecipient(ctx, req.Address); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "保存失败")
		return
	}
	response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) RemoveEmail(ctx *gin.Context) {
	var req emailAddrRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
		return
	}
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	if err := svc.RemoveEmailRecipient(ctx, req.Address); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "删除失败")
		return
	}
	response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) ListEmails(ctx *gin.Context) {
	svc := notifysvc.Default()
	if svc == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
		return
	}
	list, err := svc.ListEmailRecipients()
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, gin.H{"list": list})
}
