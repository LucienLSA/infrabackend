package gpuburn

import (
	"aidoc-backend/internal/domain/gpu/gpuburn"
	"aidoc-backend/internal/pkg/response"
	gpuburnsvc "aidoc-backend/internal/service/gpu/gpuburn"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// GPUBurnHandler 处理 GPU Burn API。
type GPUBurnHandler struct {
	svc *gpuburnsvc.Service
}

// NewGPUBurnHandler 创建 handler。
func NewGPUBurnHandler(svc *gpuburnsvc.Service) *GPUBurnHandler {
	return &GPUBurnHandler{svc: svc}
}

// Start 启动测试。
func (h *GPUBurnHandler) Start(ctx *gin.Context) {
	var req gpuburn.Config
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	resp, err := h.svc.Start(ctx.Request.Context(), req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), err.Error())
		return
	}
	response.Ok(ctx, resp)
}

// Status 返回测试状态。
func (h *GPUBurnHandler) Status(ctx *gin.Context) {
	test, ok := h.svc.Status(ctx.Request.Context(), ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	response.Ok(ctx, test)
}

// Results 返回测试结果。
func (h *GPUBurnHandler) Results(ctx *gin.Context) {
	results, ok := h.svc.Results(ctx.Request.Context(), ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	response.Ok(ctx, results)
}

// Cancel 取消测试。
func (h *GPUBurnHandler) Cancel(ctx *gin.Context) {
	if !h.svc.Cancel(ctx.Request.Context(), ctx.Param("test_id")) {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在或无法取消")
		return
	}
	response.Ok(ctx, "测试已取消")
}

// List 返回测试列表。
func (h *GPUBurnHandler) List(ctx *gin.Context) {
	items := h.svc.List(ctx.Request.Context())
	id := strings.TrimSpace(ctx.Query("test_id"))
	filtered := make([]gpuburn.Test, 0, len(items))
	for _, it := range items {
		if id != "" && it.TestID != id {
			continue
		}
		filtered = append(filtered, it)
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
			size = 10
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

// ServersStatus 检查服务器状态。
func (h *GPUBurnHandler) ServersStatus(ctx *gin.Context) {
	var req struct {
		Servers []string `json:"servers"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || len(req.Servers) == 0 {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "服务器列表不能为空")
		return
	}
	status := h.svc.ServersStatus(req.Servers)
	response.Ok(ctx, status)
}

// Cleanup 清理旧测试。
func (h *GPUBurnHandler) Cleanup(ctx *gin.Context) {
	var req struct {
		MaxAgeHours int `json:"max_age_hours"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.MaxAgeHours <= 0 {
		req.MaxAgeHours = 24
	}
	removed := h.svc.Cleanup(req.MaxAgeHours)
	response.Ok(ctx, gin.H{
		"message":     "清理完成",
		"removed_cnt": removed,
	})
}

// Health 健康检查。
func (h *GPUBurnHandler) Health(ctx *gin.Context) {
	response.Ok(ctx, h.svc.Health(ctx.Request.Context()))
}
