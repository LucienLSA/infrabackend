package envcheck

import (
	"io"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/envcheck"
	"aidoc-backend/internal/pkg/response"
	envrepo "aidoc-backend/internal/repo/envcheck"
	envsvc "aidoc-backend/internal/service/envcheck/server"

	"github.com/gin-gonic/gin"
)

// EnvCheckHandler 负责环境检查服务器接口。
type EnvCheckHandler struct {
	svc *envsvc.Service
}

type batchCheckRequest struct {
	ServerIDs []int `json:"server_ids"`
}

type createTaskRequest struct {
	TaskName       string `json:"task_name" binding:"required"`
	TaskType       string `json:"task_type" binding:"required"`
	TargetType     string `json:"target_type" binding:"required"`
	TargetServers  []int  `json:"target_servers"`
	TargetSwitches []int  `json:"target_switches"`
	CheckConfigID  int    `json:"check_config_id"`
	ScheduledAt    string `json:"scheduled_at"`
}

type configRequest struct {
	ConfigName  string         `json:"config_name" binding:"required"`
	ServerType  string         `json:"server_type" binding:"required"`
	Description string         `json:"description"`
	CheckItems  map[string]any `json:"check_items" binding:"required"`
	IsActive    *bool          `json:"is_active"`
	CreatedBy   string         `json:"created_by"`
}

func (r configRequest) toDomain(id int) envcheck.Config {
	active := true
	if r.IsActive != nil {
		active = *r.IsActive
	}
	return envcheck.Config{
		ID:          id,
		ConfigName:  r.ConfigName,
		ServerType:  r.ServerType,
		Description: r.Description,
		CheckItems:  r.CheckItems,
		IsActive:    active,
		CreatedBy:   r.CreatedBy,
	}
}

// NewEnvCheckHandler 创建处理器。
func NewEnvCheckHandler(svc *envsvc.Service) *EnvCheckHandler {
	return &EnvCheckHandler{svc: svc}
}

// Servers 返回分页列表。
func (h *EnvCheckHandler) Servers(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("pageSize")
	hasPage := strings.TrimSpace(pageStr) != "" || strings.TrimSpace(sizeStr) != ""
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}
	} else {
		page = 1
		pageSize = 0
	}

	filters := envrepo.Filters{
		Page:       page,
		PageSize:   pageSize,
		Search:     ctx.Query("search"),
		Status:     ctx.Query("status"),
		ServerType: ctx.Query("server_type"),
		Location:   ctx.Query("location"),
	}

	items, total, err := h.svc.List(ctx.Request.Context(), filters)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取环境检查服务器失败")
		return
	}
	response.Ok(ctx, gin.H{
		"items": items,
		"total": total,
	})
}

// Stats 返回统计。
func (h *EnvCheckHandler) Stats(ctx *gin.Context) {
	stats, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取环境检查统计失败")
		return
	}
	response.Ok(ctx, stats)
}

// Configs 返回检查配置列表。
func (h *EnvCheckHandler) Configs(ctx *gin.Context) {
	var isActive *bool
	if val := ctx.Query("is_active"); val != "" {
		parsed, err := strconv.ParseBool(val)
		if err != nil {
			response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "is_active 参数无效")
			return
		}
		isActive = &parsed
	}

	configs, err := h.svc.Configs(ctx.Request.Context(), ctx.Query("server_type"), isActive)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取检查配置失败")
		return
	}
	response.Ok(ctx, configs)
}

// ConfigDetail 返回单个配置。
func (h *EnvCheckHandler) ConfigDetail(ctx *gin.Context) {
	configID, err := strconv.Atoi(ctx.Param("config_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的配置ID")
		return
	}
	cfg, svcErr := h.svc.ConfigByID(ctx.Request.Context(), configID)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "获取配置失败")
		return
	}
	response.Ok(ctx, cfg)
}

// DefaultConfig 返回默认配置。
func (h *EnvCheckHandler) DefaultConfig(ctx *gin.Context) {
	serverType := ctx.Param("server_type")
	cfg, ok := h.svc.DefaultConfig(serverType)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "未找到指定服务器类型的默认配置")
		return
	}
	response.Ok(ctx, cfg)
}

// CreateConfig 新建配置。
func (h *EnvCheckHandler) CreateConfig(ctx *gin.Context) {
	var req configRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	cfg, err := h.svc.CreateOrUpdateConfig(ctx.Request.Context(), req.toDomain(0))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeAddRes, err.Error(), "创建配置失败")
		return
	}
	response.Ok(ctx, cfg)
}

// UpdateConfig 更新配置。
func (h *EnvCheckHandler) UpdateConfig(ctx *gin.Context) {
	configID, err := strconv.Atoi(ctx.Param("config_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的配置ID")
		return
	}
	var req configRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	cfg, svcErr := h.svc.CreateOrUpdateConfig(ctx.Request.Context(), req.toDomain(configID))
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeUpdateRes, svcErr.Error(), "更新配置失败")
		return
	}
	response.Ok(ctx, cfg)
}

// DeleteConfig 软删除配置。
func (h *EnvCheckHandler) DeleteConfig(ctx *gin.Context) {
	configID, err := strconv.Atoi(ctx.Param("config_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的配置ID")
		return
	}
	if err := h.svc.DeleteConfig(ctx.Request.Context(), configID); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeRemoveRes, err.Error(), "删除配置失败")
		return
	}
	response.Ok(ctx, gin.H{"id": configID})
}

// ConfigSummary 返回配置统计。
func (h *EnvCheckHandler) ConfigSummary(ctx *gin.Context) {
	summary, err := h.svc.ConfigSummary(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取配置统计失败")
		return
	}
	response.Ok(ctx, summary)
}

// ExecuteCheck 执行单个服务器检查。
func (h *EnvCheckHandler) ExecuteCheck(ctx *gin.Context) {
	serverID, err := strconv.Atoi(ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	result, execErr := h.svc.ExecuteCheck(ctx.Request.Context(), serverID)
	if execErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, execErr.Error(), "执行检查失败")
		return
	}
	response.Ok(ctx, result)
}

// BatchCheck 批量执行检查。
func (h *EnvCheckHandler) BatchCheck(ctx *gin.Context) {
	var req batchCheckRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	if len(req.ServerIDs) == 0 {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "server_ids 不能为空")
		return
	}

	result, err := h.svc.BatchCheck(ctx.Request.Context(), req.ServerIDs)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "批量检查执行失败")
		return
	}
	response.Ok(ctx, result)
}

// ExecutionSummary 返回最近一次检查摘要。
func (h *EnvCheckHandler) ExecutionSummary(ctx *gin.Context) {
	serverID, err := strconv.Atoi(ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	summary, svcErr := h.svc.ExecutionSummary(ctx.Request.Context(), serverID)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "未找到检查结果")
		return
	}
	response.Ok(ctx, summary)
}

// ExcelData 返回导入的 Excel 数据。
func (h *EnvCheckHandler) ExcelData(ctx *gin.Context) {
	data, err := h.svc.ExcelData(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取Excel数据失败")
		return
	}
	response.Ok(ctx, data)
}

// DeploymentProgress 返回部署进度。
func (h *EnvCheckHandler) DeploymentProgress(ctx *gin.Context) {
	data, err := h.svc.DeploymentProgress(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取部署进度失败")
		return
	}
	response.Ok(ctx, data)
}

// Alerts 返回自动告警列表。
func (h *EnvCheckHandler) Alerts(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	if strings.TrimSpace(pageStr) == "" {
		pageStr = "1"
	}
	sizeStr := ctx.Query("page_size")
	if strings.TrimSpace(sizeStr) == "" {
		sizeStr = "10"
	}
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	filter := envcheck.AlertFilter{
		Page:       page,
		PageSize:   size,
		ServerType: ctx.Query("server_type"),
		Since:      ctx.Query("since"),
	}
	if v := ctx.Query("min_consecutive"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.MinConsecutive = n
		}
	}
	result, err := h.svc.Alerts(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取告警列表失败")
		return
	}
	response.Ok(ctx, result)
}

// ApplyParseResult 保存解析结果。
func (h *EnvCheckHandler) ApplyParseResult(ctx *gin.Context) {
	var req envcheck.ApplyParseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	result, err := h.svc.ApplyParseResult(ctx.Request.Context(), req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "保存解析结果失败")
		return
	}
	response.Ok(ctx, result)
}

// 自注册：在包初始化时登记当前模块的路由。
// 提醒：新增接口时在此处补充，不要忘记。
// 路由注册由模块进行

// UploadLLD 处理上传的 Excel/LLD 文件（当前仅支持 Excel）。
func (h *EnvCheckHandler) UploadLLD(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "未找到上传文件")
		return
	}
	reader, err := file.Open()
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseRes, err.Error(), "读取上传文件失败")
		return
	}
	defer reader.Close()

	content, err := io.ReadAll(reader)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseRes, err.Error(), "读取文件内容失败")
		return
	}
	result, err := h.svc.UploadFile(ctx.Request.Context(), file.Filename, content)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "文件处理失败")
		return
	}
	response.Ok(ctx, result)
}

// Tasks 返回任务分页。
func (h *EnvCheckHandler) Tasks(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("pageSize")
	hasPage := strings.TrimSpace(pageStr) != "" || strings.TrimSpace(sizeStr) != ""
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 10
		}
	} else {
		page = 1
		size = 0
	}
	filter := envcheck.TaskFilter{
		Page:     page,
		PageSize: size,
		Status:   ctx.Query("status"),
		TaskType: ctx.Query("task_type"),
	}

	result, err := h.svc.ListTasks(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取任务列表失败")
		return
	}
	response.Ok(ctx, result)
}

// TaskDetail 返回任务详情。
func (h *EnvCheckHandler) TaskDetail(ctx *gin.Context) {
	taskID, err := strconv.Atoi(ctx.Param("task_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的任务ID")
		return
	}

	task, svcErr := h.svc.TaskDetail(ctx.Request.Context(), taskID)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "获取任务详情失败")
		return
	}
	response.Ok(ctx, task)
}

// CreateTask 新建任务。
func (h *EnvCheckHandler) CreateTask(ctx *gin.Context) {
	var req createTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	task, err := h.svc.CreateTask(ctx.Request.Context(), envcheck.TaskCreateRequest{
		TaskName:       req.TaskName,
		TaskType:       req.TaskType,
		TargetType:     req.TargetType,
		TargetServers:  req.TargetServers,
		TargetSwitches: req.TargetSwitches,
		CheckConfigID:  req.CheckConfigID,
		ScheduledAt:    req.ScheduledAt,
	})
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeAddRes, err.Error(), "创建任务失败")
		return
	}
	response.Ok(ctx, task)
}

// UploadHistory 返回上传记录。
func (h *EnvCheckHandler) UploadHistory(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("pageSize")
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if page <= 0 {
		page = 1
	}
	if sizeStr == "" {
		size = 0
	} else if size <= 0 {
		size = 10
	}
	result, err := h.svc.UploadHistory(ctx.Request.Context(), page, size)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取上传记录失败")
		return
	}
	response.Ok(ctx, result)
}

// ExecutionStart 批量执行检查。
func (h *EnvCheckHandler) ExecutionStart(ctx *gin.Context) {
	var req envcheck.ExecutionStartRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	resp, err := h.svc.StartExecution(ctx.Request.Context(), req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), err.Error())
		return
	}
	response.Ok(ctx, resp)
}

// ExecutionResults 返回服务器检查记录。
func (h *EnvCheckHandler) ExecutionResults(ctx *gin.Context) {
	serverID, err := strconv.Atoi(ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "50"))
	results, svcErr := h.svc.CheckResults(ctx.Request.Context(), serverID, limit)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "获取检查结果失败")
		return
	}
	response.Ok(ctx, results)
}

// ExecutionBatchSummary 返回批量汇总。
func (h *EnvCheckHandler) ExecutionBatchSummary(ctx *gin.Context) {
	raw := ctx.Query("server_ids")
	if raw == "" {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "server_ids 参数不能为空")
		return
	}
	parts := strings.Split(raw, ",")
	var ids []int
	for _, part := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "server_ids 参数无效")
		return
	}
	result, err := h.svc.BatchSummary(ctx.Request.Context(), ids)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取批量汇总失败")
		return
	}
	response.Ok(ctx, result)
}

// Detail 返回服务器详情。
func (h *EnvCheckHandler) Detail(ctx *gin.Context) {
	serverID, err := strconv.Atoi(ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	detail, svcErr := h.svc.Detail(ctx.Request.Context(), serverID)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "获取服务器详情失败")
		return
	}
	response.Ok(ctx, detail)
}

// History 返回检查历史。
func (h *EnvCheckHandler) History(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("pageSize")
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(sizeStr)
	serverID, _ := strconv.Atoi(ctx.Query("server_id"))

	filters := envrepo.HistoryFilters{
		Page: func() int {
			if page <= 0 {
				return 1
			}
			return page
		}(),
		PageSize: func() int {
			if sizeStr == "" {
				return 0
			}
			if pageSize <= 0 {
				return 10
			}
			return pageSize
		}(),
		ServerID: serverID,
	}
	if start := ctx.Query("startDate"); start != "" {
		if t, err := time.Parse(time.RFC3339, start); err == nil {
			filters.StartDate = t
		}
	}
	if end := ctx.Query("endDate"); end != "" {
		if t, err := time.Parse(time.RFC3339, end); err == nil {
			filters.EndDate = t
		}
	}

	items, total, err := h.svc.History(ctx.Request.Context(), filters)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取历史记录失败")
		return
	}
	response.Ok(ctx, gin.H{
		"list":     items,
		"total":    total,
		"page":     filters.Page,
		"pageSize": filters.PageSize,
	})
}

// RefreshServer 兼容旧 `/refresh/{id}`。
func (h *EnvCheckHandler) RefreshServer(ctx *gin.Context) {
	serverID, err := strconv.Atoi(ctx.Param("server_id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	result, svcErr := h.svc.ExecuteCheck(ctx.Request.Context(), serverID)
	if svcErr != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, svcErr.Error(), "刷新服务器环境信息失败")
		return
	}
	response.Ok(ctx, result)
}

// RefreshAll 兼容旧 `/refresh-all`。
func (h *EnvCheckHandler) RefreshAll(ctx *gin.Context) {
	result, err := h.svc.RefreshAll(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "批量刷新失败")
		return
	}
	response.Ok(ctx, result)
}
