package p2pbandwidth

import (
	dom "aidoc-backend/internal/domain/gpu/p2pbandwidth"
	"aidoc-backend/internal/pkg/response"
	p2psvc "aidoc-backend/internal/service/gpu/p2pbandwidth"

	"github.com/gin-gonic/gin"
)

type Handler struct{ svc *p2psvc.Service }

func NewHandler(s *p2psvc.Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Start(ctx *gin.Context) {
	var req dom.StartRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "参数错误")
		return
	}
	t, err := h.svc.Start(ctx.Request.Context(), req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "启动失败")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) Get(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := h.svc.Get(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "未找到任务")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) List(ctx *gin.Context) { response.Ok(ctx, h.svc.List(ctx.Request.Context())) }

func (h *Handler) Cancel(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := h.svc.Cancel(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "取消失败")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) Status(ctx *gin.Context) { response.Ok(ctx, h.svc.Status(ctx.Request.Context())) }
