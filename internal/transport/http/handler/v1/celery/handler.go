package celery

import (
	"aidoc-backend/internal/domain/celery"
	"aidoc-backend/internal/pkg/response"
	celerysvc "aidoc-backend/internal/service/celery"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CeleryHandler 处理Celery相关的HTTP请求
type CeleryHandler struct {
	service celerysvc.Service
	logger  *zap.Logger
}

// NewCeleryHandler 创建Celery处理器实例
func NewCeleryHandler(service celerysvc.Service) *CeleryHandler {
	return &CeleryHandler{
		service: service,
		logger:  zap.L(),
	}
}

// CallTask 调用 Python Celery 任务
// @Summary      调用 Python Celery 任务
// @Description  同步调用 Python Celery 任务并等待结果
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.CallTaskRequest  true  "调用任务请求"
// @Success      200      {object}  celery.CallTaskResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/call [post]
// POST /api/v1/celery/call
func (h *CeleryHandler) CallTask(ctx *gin.Context) {
	var req celery.CallTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("调用 Celery 任务",
		zap.String("task_name", req.TaskName),
		zap.Any("args", req.Args))

	result, err := h.service.CallTask(req)
	if err != nil {
		h.logger.Error("调用 Celery 任务失败",
			zap.String("task_name", req.TaskName),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// ExecuteSSHCommand executes SSH commands on remote hosts
// @Summary      Execute SSH commands
// @Description  Execute SSH commands on remote hosts via bastion host
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.SSHRequest  true  "SSH command request"
// @Success      200      {object}  celery.SSHResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/ssh-command [post]
// POST /api/v1/celery/ssh-command
func (h *CeleryHandler) ExecuteSSHCommand(ctx *gin.Context) {
	var req celery.SSHRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("Execute SSH commands",
		zap.String("proxy_host", req.ProxyHost),
		zap.Int("proxy_port", req.ProxyPort),
		zap.Int("targets_count", len(req.Targets)))

	result, err := h.service.ExecuteSSHCommand(req)
	if err != nil {
		h.logger.Error("Execute SSH commands failed",
			zap.String("proxy_host", req.ProxyHost),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// UploadFile uploads files to remote hosts via SSH
// @Summary      Upload files via SSH
// @Description  Upload files to remote hosts via bastion host
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.UploadFileRequest  true  "File upload request"
// @Success      200      {object}  celery.UploadFileResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/upload-file [post]
// POST /api/v1/celery/upload-file
func (h *CeleryHandler) UploadFile(ctx *gin.Context) {
	var req celery.UploadFileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("Upload files via SSH",
		zap.String("proxy_host", req.ProxyHost),
		zap.Int("proxy_port", req.ProxyPort),
		zap.Int("targets_count", len(req.Targets)),
		zap.String("local_path", req.LocalPath),
		zap.String("remote_path", req.RemotePath))

	result, err := h.service.UploadFile(req)
	if err != nil {
		h.logger.Error("Upload files via SSH failed",
			zap.String("proxy_host", req.ProxyHost),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// CallTaskAsync 异步调用 Python Celery 任务（不等待结果）
// @Summary      异步调用 Python Celery 任务
// @Description  异步调用 Python Celery 任务，不等待结果直接返回
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.CallTaskRequest  true  "调用任务请求"
// @Success      200      {object}  celery.CallTaskResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/call-async [post]
// POST /api/v1/celery/call-async
func (h *CeleryHandler) CallTaskAsync(ctx *gin.Context) {
	var req celery.CallTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("异步调用 Celery 任务",
		zap.String("task_name", req.TaskName),
		zap.Any("args", req.Args))

	result, err := h.service.CallTaskAsync(req)
	if err != nil {
		h.logger.Error("调用 Celery 任务失败",
			zap.String("task_name", req.TaskName),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// GetTaskStatus 获取任务状态
// @Summary      获取任务状态
// @Description  根据任务 ID 获取任务的执行状态和结果
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.GetTaskStatusRequest  true  "获取任务状态请求"
// @Success      200      {object}  celery.GetTaskStatusResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/task-status [post]
// POST /api/v1/celery/task-status
func (h *CeleryHandler) GetTaskStatus(ctx *gin.Context) {
	var req celery.GetTaskStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("获取任务状态",
		zap.String("task_id", req.TaskID))

	result, err := h.service.GetTaskStatus(req)
	if err != nil {
		h.logger.Error("获取任务状态失败",
			zap.String("task_id", req.TaskID),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// RevokeTask 终止任务
// @Summary      终止任务
// @Description  根据任务 ID 终止任务的执行
// @Tags         Celery
// @Accept       json
// @Produce      json
// @Param        request  body      celery.RevokeTaskRequest  true  "终止任务请求"
// @Success      200      {object}  celery.RevokeTaskResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /celery/revoke [post]
// POST /api/v1/celery/revoke
func (h *CeleryHandler) RevokeTask(ctx *gin.Context) {
	var req celery.RevokeTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Err(ctx, response.ErrorCodeParameterInvalid, err.Error())
		return
	}

	h.logger.Info("终止任务",
		zap.String("task_id", req.TaskID))

	result, err := h.service.RevokeTask(req)
	if err != nil {
		h.logger.Error("终止任务失败",
			zap.String("task_id", req.TaskID),
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	if result == nil {
		response.ErrWithMsg(ctx, response.ErrorCodeOverload, "Celery 客户端未初始化", "请检查配置")
		return
	}

	response.Ok(ctx, result)
}

// StartWorker 启动 Celery Worker
// @Summary      启动 Celery Worker
// @Description  启动 Celery Worker 进程
// @Tags         Celery
// @Produce      json
// @Success      200      {object}  celery.CeleryActionResponse
// @Failure      500      {object}  map[string]string
// @Router       /celery/start [post]
// POST /celery/start
func (h *CeleryHandler) StartWorker(ctx *gin.Context) {
	h.logger.Info("启动 Celery Worker")

	result, err := h.service.StartWorker()
	if err != nil {
		h.logger.Error("启动 Celery Worker 失败",
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	response.Ok(ctx, result)
}

// StopWorker 停止 Celery Worker
// @Summary      停止 Celery Worker
// @Description  停止 Celery Worker 进程
// @Tags         Celery
// @Produce      json
// @Success      200      {object}  celery.CeleryActionResponse
// @Failure      500      {object}  map[string]string
// @Router       /celery/stop [post]
// POST /celery/stop
func (h *CeleryHandler) StopWorker(ctx *gin.Context) {
	h.logger.Info("停止 Celery Worker")

	result, err := h.service.StopWorker()
	if err != nil {
		h.logger.Error("停止 Celery Worker 失败",
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	response.Ok(ctx, result)
}

// GetWorkerStatus 获取 Celery Worker 状态
// @Summary      获取 Celery Worker 状态
// @Description  获取 Celery Worker 的运行状态
// @Tags         Celery
// @Produce      json
// @Success      200      {object}  celery.CeleryActionResponse
// @Failure      500      {object}  map[string]string
// @Router       /celery/status [get]
// GET /celery/status
func (h *CeleryHandler) GetWorkerStatus(ctx *gin.Context) {
	h.logger.Info("获取 Celery Worker 状态")

	result, err := h.service.GetWorkerStatus()
	if err != nil {
		h.logger.Error("获取 Celery Worker 状态失败",
			zap.Error(err))
		response.Err(ctx, response.ErrorCodeThirdParty, err.Error())
		return
	}

	response.Ok(ctx, result)
}
