package notify

import (
    "aidoc-backend/internal/pkg/response"
    notifysvc "aidoc-backend/internal/service/notify"

    "github.com/gin-gonic/gin"
)

type channelAddrRequest struct {
    Address string `json:"address" binding:"required"`
}

func (h *Handler) AddFeishu(ctx *gin.Context) {
    var req channelAddrRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
        return
    }
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    if err := svc.AddRecipient(ctx, "feishu", req.Address); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "保存失败")
        return
    }
    response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) RemoveFeishu(ctx *gin.Context) {
    var req channelAddrRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
        return
    }
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    if err := svc.RemoveRecipient(ctx, "feishu", req.Address); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "删除失败")
        return
    }
    response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) ListFeishu(ctx *gin.Context) {
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    list, err := svc.ListRecipients("feishu")
    if err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
        return
    }
    response.Ok(ctx, gin.H{"list": list})
}

func (h *Handler) AddDingTalk(ctx *gin.Context) {
    var req channelAddrRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
        return
    }
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    if err := svc.AddRecipient(ctx, "dingtalk", req.Address); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "保存失败")
        return
    }
    response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) RemoveDingTalk(ctx *gin.Context) {
    var req channelAddrRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeParseText, "", "地址不能为空")
        return
    }
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    if err := svc.RemoveRecipient(ctx, "dingtalk", req.Address); err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "删除失败")
        return
    }
    response.Ok(ctx, gin.H{"address": req.Address})
}

func (h *Handler) ListDingTalk(ctx *gin.Context) {
    svc := notifysvc.Default()
    if svc == nil {
        response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, "", "通知服务未初始化")
        return
    }
    list, err := svc.ListRecipients("dingtalk")
    if err != nil {
        response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
        return
    }
    response.Ok(ctx, gin.H{"list": list})
}

