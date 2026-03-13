package gpustress

import (
	"math"
	"strconv"

	"aidoc-backend/internal/domain/gpu/gpustress"
	"aidoc-backend/internal/pkg/response"
	gpustresssvc "aidoc-backend/internal/service/gpu/gpustress"

	"github.com/gin-gonic/gin"
)

// GPUStressHandler 处理 GPU 压测 API。
type GPUStressHandler struct {
	svc *gpustresssvc.Service
}

// NewGPUStressHandler 构造 handler。
func NewGPUStressHandler(svc *gpustresssvc.Service) *GPUStressHandler {
	return &GPUStressHandler{svc: svc}
}

// Start 启动测试。
func (h *GPUStressHandler) Start(ctx *gin.Context) {
	var req gpustress.Request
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

// Detail 返回测试详情。
func (h *GPUStressHandler) Detail(ctx *gin.Context) {
	test, ok := h.svc.Get(ctx.Request.Context(), ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	response.Ok(ctx, test)
}

// List 返回测试列表。
func (h *GPUStressHandler) List(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	if hasPage {
		page, _ := strconv.Atoi(pageStr)
		size, _ := strconv.Atoi(sizeStr)
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 10
		}
		tests, total := h.svc.History(ctx.Request.Context(), page, size)
		response.Ok(ctx, gpustress.ListResponse{Tests: tests, Total: total, Page: page, PageSize: size})
		return
	}
	tests, total := h.svc.History(ctx.Request.Context(), 1, math.MaxInt32)
	response.Ok(ctx, gpustress.ListResponse{Tests: tests, Total: total, Page: 1, PageSize: total})
}

// Cancel 取消测试。
func (h *GPUStressHandler) Cancel(ctx *gin.Context) {
	if !h.svc.Cancel(ctx.Request.Context(), ctx.Param("test_id")) {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在或无法取消")
		return
	}
	response.Ok(ctx, "测试已取消")
}

// TestTypes 返回测试类型。
func (h *GPUStressHandler) TestTypes(ctx *gin.Context) {
	response.Ok(ctx, h.svc.TestTypes())
}

// Status 返回服务状态。
func (h *GPUStressHandler) Status(ctx *gin.Context) {
	response.Ok(ctx, gpustress.StatusResponse{
		Success: true,
		Message: "获取服务状态成功",
		Status:  h.svc.ServiceStatus(ctx.Request.Context()),
	})
}

// Servers 返回可用服务器。
func (h *GPUStressHandler) Servers(ctx *gin.Context) {
	servers, err := h.svc.Servers(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取服务器失败")
		return
	}
	response.Ok(ctx, gin.H{
		"success": true,
		"message": "获取服务器列表成功",
		"servers": servers,
	})
}

// Logs 返回测试日志。
func (h *GPUStressHandler) Logs(ctx *gin.Context) {
	logs, ok := h.svc.Logs(ctx.Request.Context(), ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	response.Ok(ctx, gin.H{
		"logs": logs,
	})
}
