package dcgm

import (
	"math"
	"strconv"

	"aidoc-backend/internal/domain/dcgm"
	"aidoc-backend/internal/pkg/response"
	dcgmservice "aidoc-backend/internal/service/dcgm"

	"github.com/gin-gonic/gin"
)

// DCGMHandler 提供 DCGM 测试接口。
type DCGMHandler struct {
	svc *dcgmservice.Service
}

// NewDCGMHandler 创建 handler。
func NewDCGMHandler(svc *dcgmservice.Service) *DCGMHandler {
	return &DCGMHandler{svc: svc}
}

// Start 启动测试。
func (h *DCGMHandler) Start(ctx *gin.Context) {
	var req dcgm.TestRequest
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
func (h *DCGMHandler) Detail(ctx *gin.Context) {
	test, ok := h.svc.Get(ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	resp := dcgm.TestResponse{
		Success:           true,
		Message:           "获取测试信息成功",
		TestID:            test.TestID,
		EstimatedDuration: test.Request.Duration + 30,
		Test:              test,
	}
	response.Ok(ctx, resp)
}

// List 返回测试列表。
func (h *DCGMHandler) List(ctx *gin.Context) {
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
		tests, total := h.svc.List(page, size)
		response.Ok(ctx, dcgm.TestListResponse{Success: true, Message: "获取测试列表成功", Tests: tests, Total: total, Page: page, PageSize: size})
		return
	}
	tests, total := h.svc.List(1, math.MaxInt32)
	response.Ok(ctx, dcgm.TestListResponse{Success: true, Message: "获取测试列表成功", Tests: tests, Total: total, Page: 1, PageSize: total})
}

// Cancel 取消测试。
func (h *DCGMHandler) Cancel(ctx *gin.Context) {
	if !h.svc.Cancel(ctx.Param("test_id")) {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在或无法取消")
		return
	}
	response.Ok(ctx, gin.H{
		"success": true,
		"message": "测试已取消",
	})
}

// TestTypes 返回类型。
func (h *DCGMHandler) TestTypes(ctx *gin.Context) {
	response.Ok(ctx, gin.H{
		"success":    true,
		"message":    "获取测试类型成功",
		"test_types": h.svc.TestTypes(),
	})
}

// Status 返回服务状态。
func (h *DCGMHandler) Status(ctx *gin.Context) {
	response.Ok(ctx, dcgm.StatusResponse{
		Success: true,
		Message: "DCGM 服务运行正常",
		Status:  h.svc.Status(),
	})
}

// Logs 返回日志。
func (h *DCGMHandler) Logs(ctx *gin.Context) {
	logs, ok := h.svc.Logs(ctx.Param("test_id"))
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "测试不存在")
		return
	}
	response.Ok(ctx, gin.H{
		"logs": logs,
	})
}
