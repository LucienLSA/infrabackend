package batchinstall

import (
	"aidoc-backend/internal/domain/batchinstall"
	"aidoc-backend/internal/pkg/logger"
	"aidoc-backend/internal/pkg/response"
	batchsvc "aidoc-backend/internal/service/batchinstall"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// BatchInstallHandler 处理批量装机接口。
type BatchInstallHandler struct {
	svc *batchsvc.Service
}

// NewBatchInstallHandler 创建 handler。
func NewBatchInstallHandler(svc *batchsvc.Service) *BatchInstallHandler {
	return &BatchInstallHandler{svc: svc}
}

// Templates 返回模板列表。
// @Summary      获取模板列表
// @Description  获取批量安装的模板列表
// @Tags         BatchInstall
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]string
// @Router       /batch-install/templates [get]
func (h *BatchInstallHandler) Templates(ctx *gin.Context) {
	result, err := h.svc.Templates(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取模板失败")
		return
	}
	response.Ok(ctx, result)
}

// ServicesStatus 返回服务状态。
func (h *BatchInstallHandler) ServicesStatus(ctx *gin.Context) {
	result, err := h.svc.ServicesStatus(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取服务状态失败")
		return
	}
	response.Ok(ctx, result)
}

// StartServices 启动服务。
func (h *BatchInstallHandler) StartServices(ctx *gin.Context) {
	if err := h.svc.StartServices(ctx.Request.Context()); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "启动服务失败")
		return
	}
	response.Ok(ctx, "服务启动成功")
}

// ISOList 返回镜像。
func (h *BatchInstallHandler) ISOList(ctx *gin.Context) {
	result, err := h.svc.ISOList(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取 ISO 列表失败")
		return
	}
	response.Ok(ctx, result)
}

// UploadISO 占位实现。
func (h *BatchInstallHandler) UploadISO(ctx *gin.Context) {
	response.Ok(ctx, gin.H{
		"message": "ISO 上传成功",
	})
}

// CreateAutoinstall 创建模板。
func (h *BatchInstallHandler) CreateAutoinstall(ctx *gin.Context) {
	var payload struct {
		TemplateName string                     `json:"template_name"`
		TemplateType string                     `json:"template_type"`
		Config       batchinstall.InstallConfig `json:"config"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	path, err := h.svc.CreateAutoinstall(ctx.Request.Context(), payload.TemplateName, payload.TemplateType, payload.Config)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeAddRes, err.Error(), "创建模板失败")
		return
	}
	response.Ok(ctx, gin.H{"path": path})
}

// StartBatchInstall 启动任务。
func (h *BatchInstallHandler) StartBatchInstall(ctx *gin.Context) {
	var req batchinstall.BatchInstallRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	result := h.svc.StartBatchInstall(ctx.Request.Context(), req)
	response.Ok(ctx, result)
}

// Task 返回单个任务。
func (h *BatchInstallHandler) Task(ctx *gin.Context) {
	taskID := ctx.Param("task_id")
	task, ok := h.svc.Task(taskID)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "任务不存在")
		return
	}
	response.Ok(ctx, task)
}

// Tasks 返回任务列表。
func (h *BatchInstallHandler) Tasks(ctx *gin.Context) {
	tasks := h.svc.Tasks()
	qid := strings.TrimSpace(ctx.Query("task_id"))
	filtered := make([]batchinstall.BatchInstallResponse, 0, len(tasks))
	for _, t := range tasks {
		if qid != "" && t.TaskID != qid {
			continue
		}
		filtered = append(filtered, t)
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
		response.Ok(ctx, gin.H{"tasks": filtered})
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
	response.Ok(ctx, gin.H{"tasks": filtered[start:end]})
}

// CancelTask 取消任务。
func (h *BatchInstallHandler) CancelTask(ctx *gin.Context) {
	if ok := h.svc.CancelTask(ctx.Param("task_id")); !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "任务不存在")
		return
	}
	response.Ok(ctx, "任务已取消")
}

// Logs 返回日志。
func (h *BatchInstallHandler) Logs(ctx *gin.Context) {
	taskID := ctx.Param("task_id")
	targetIP := ctx.Param("target_ip")
	logs, ok := h.svc.Logs(taskID, targetIP)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "未找到指定日志")
		return
	}
	response.Ok(ctx, gin.H{"logs": logs})
}

// RedfishBoot 执行 Redfish 启动配置和重置操作。
func (h *BatchInstallHandler) RedfishBoot(ctx *gin.Context) {
	var req batchinstall.RedfishBootRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.L().Error("RedfishBoot 请求体解析失败",
			zap.Error(err),
			zap.String("client_ip", ctx.ClientIP()),
		)
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}

	logger.L().Info("开始执行 RedfishBoot 操作",
		zap.String("client_ip", ctx.ClientIP()),
		zap.Any("request", req),
	)

	result, err := h.svc.RedfishBoot(ctx.Request.Context(), req)
	if err != nil {
		logger.L().Error("RedfishBoot 操作失败",
			zap.Error(err),
			zap.String("client_ip", ctx.ClientIP()),
			zap.Any("request", req),
		)
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "Redfish 操作失败")
		return
	}

	logger.L().Info("RedfishBoot 操作成功",
		zap.String("client_ip", ctx.ClientIP()),
		zap.Any("result", result),
	)

	response.Ok(ctx, result)
}

// PXEDeploy 执行 PXE 部署操作。
// @Summary      执行 PXE 部署操作
// @Description  配置并启动 PXE 部署服务，支持 Ubuntu 和 CentOS 系统
// @Tags         BatchInstall
// @Accept       json
// @Produce      json
// @Param        request  body      batchinstall.PXEDeployRequest  true  "PXE 部署配置"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /batch-install/pxe/deploy [post]
func (h *BatchInstallHandler) PXEDeploy(ctx *gin.Context) {
	var req batchinstall.PXEDeployRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.L().Error("PXEDeploy 请求体解析失败",
			zap.Error(err),
			zap.String("client_ip", ctx.ClientIP()),
		)
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}

	logger.L().Info("开始执行 PXEDeploy 操作",
		zap.String("client_ip", ctx.ClientIP()),
		zap.Any("request", req),
	)

	result, err := h.svc.PXEDeploy(ctx.Request.Context(), req)
	if err != nil {
		logger.L().Error("PXEDeploy 操作失败",
			zap.Error(err),
			zap.String("client_ip", ctx.ClientIP()),
			zap.Any("request", req),
		)
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "PXE 部署失败")
		return
	}

	logger.L().Info("PXEDeploy 操作成功",
		zap.String("client_ip", ctx.ClientIP()),
		zap.Any("result", result),
	)

	response.Ok(ctx, result)
}
