package serverlist

import (
	"aidoc-backend/internal/pkg/response"
	"aidoc-backend/internal/service/serverlist"

	"github.com/gin-gonic/gin"
)

// ServerListHandler 负责统一服务器列表接口。
type ServerListHandler struct {
	svc *serverlist.Service
}

// NewServerListHandler 创建处理器。
func NewServerListHandler(svc *serverlist.Service) *ServerListHandler {
	return &ServerListHandler{svc: svc}
}

// List 返回服务器列表并支持按类型/状态过滤。
func (h *ServerListHandler) List(ctx *gin.Context) {
	serverType := ctx.Query("server_type")
	status := ctx.Query("status")

	result, err := h.svc.List(ctx.Request.Context(), serverType, status)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取服务器列表失败")
		return
	}
	response.Ok(ctx, result)
}

// Stats 返回服务器统计信息。
func (h *ServerListHandler) Stats(ctx *gin.Context) {
	result, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取服务器统计失败")
		return
	}
	response.Ok(ctx, result)
}
