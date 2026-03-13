package muxiserver

import (
	"io"
	"strconv"
	"strings"
	"time"

	muxidomain "aidoc-backend/internal/domain/muxi"
	"aidoc-backend/internal/pkg/response"
	muxisvc "aidoc-backend/internal/service/muxi/server"

	"github.com/gin-gonic/gin"
)

// MuxiServerHandler 提供沐曦相关接口。
type MuxiServerHandler struct {
	svc *muxisvc.Service
}

// NewMuxiServerHandler 创建 handler。
func NewMuxiServerHandler(svc *muxisvc.Service) *MuxiServerHandler {
	return &MuxiServerHandler{svc: svc}
}

// List 返回服务器列表。
func (h *MuxiServerHandler) List(ctx *gin.Context) {
	servers, err := h.svc.List(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取沐曦服务器失败")
		return
	}
	id := strings.TrimSpace(ctx.Query("id"))
	search := strings.ToLower(strings.TrimSpace(ctx.Query("search")))
	filtered := make([]muxidomain.Server, 0, len(servers))
	for _, s := range servers {
		if id != "" && s.ID != id {
			continue
		}
		if search != "" {
			if !strings.Contains(strings.ToLower(s.Name), search) && !strings.Contains(strings.ToLower(s.IP), search) {
				continue
			}
		}
		filtered = append(filtered, s)
	}
	total := len(filtered)
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := strings.TrimSpace(pageStr) != "" || strings.TrimSpace(sizeStr) != ""
	var page, size int
	if hasPage {
		page, _ = strconv.Atoi(pageStr)
		size, _ = strconv.Atoi(sizeStr)
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	}
	ctx.Header("X-Total-Count", strconv.Itoa(total))
	if !hasPage {
		response.Ok(ctx, filtered)
		return
	}
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	response.Ok(ctx, filtered[start:end])
}

// Stats 返回统计信息。
func (h *MuxiServerHandler) Stats(ctx *gin.Context) {
	stats, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取统计信息失败")
		return
	}
	response.Ok(ctx, stats)
}

// Refresh 刷新状态。
func (h *MuxiServerHandler) Refresh(ctx *gin.Context) {
	payload := struct {
		ServerID string `json:"server_id"`
	}{}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		payload.ServerID = ""
	}
	result, err := h.svc.Refresh(ctx.Request.Context(), payload.ServerID)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "刷新失败")
		return
	}
	response.Ok(ctx, result)
}

// Detail 返回详情。
func (h *MuxiServerHandler) Detail(ctx *gin.Context) {
	detail, err := h.svc.Detail(ctx.Request.Context(), ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取详情失败")
		return
	}
	response.Ok(ctx, detail)
}

// Init 初始化。
func (h *MuxiServerHandler) Init(ctx *gin.Context) {
	response.Ok(ctx, h.svc.Init(ctx.Request.Context()))
}

// RefreshStream 模拟流式输出。
func (h *MuxiServerHandler) RefreshStream(ctx *gin.Context) {
	ctx.Stream(func(w io.Writer) bool {
		ctx.SSEvent("message", "开始刷新沐曦服务器")
		time.Sleep(1 * time.Second)
		ctx.SSEvent("message", "刷新完成")
		return false
	})
}
