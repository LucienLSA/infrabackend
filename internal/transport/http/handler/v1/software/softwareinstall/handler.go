package softwareinstall

import (
	"aidoc-backend/internal/domain/software/softwareinstall"
	dsl "aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/response"
	svctasks "aidoc-backend/internal/service/tasks"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// SoftwareInstallHandler 处理软件安装接口。
type SoftwareInstallHandler struct{ tasks *svctasks.Service }

// NewSoftwareInstallHandler 创建 handler。
func NewSoftwareInstallHandler(tasks *svctasks.Service) *SoftwareInstallHandler {
	return &SoftwareInstallHandler{tasks: tasks}
}

// Start 启动安装。
func (h *SoftwareInstallHandler) Start(ctx *gin.Context) {
	var req softwareinstall.InstallRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	targets := make([]dsl.Target, 0, len(req.Servers))
	for _, ip := range req.Servers {
		targets = append(targets, dsl.Target{IP: strings.TrimSpace(ip), Port: 22, Username: "root", Password: ""})
	}
	g := dsl.GenericTaskRequest{
		Name:      "软件安装",
		Type:      "software_install",
		StartedBy: "",
		Targets:   targets,
		Options:   dsl.Options{Parallel: req.ParallelInstall, TimeoutSec: req.Timeout, Retry: req.RetryCount, RetryIntervalSec: 3},
		Steps:     []dsl.Step{},
	}
	if req.UpdateSystem {
		g.Steps = append(g.Steps, dsl.Step{Run: "apt-get update -y || true"})
	}
	for _, it := range req.SoftwareList {
		if !it.Selected || strings.TrimSpace(it.Name) == "" {
			continue
		}
		g.Steps = append(g.Steps, dsl.Step{Run: "apt-get install -y " + it.Name, Sudo: true})
	}
	if strings.TrimSpace(req.CustomScript) != "" {
		g.Steps = append(g.Steps, dsl.Step{UploadPath: "/tmp/aidoc/software/install.sh", UploadData: req.CustomScript})
		g.Steps = append(g.Steps, dsl.Step{Run: "chmod +x /tmp/aidoc/software/install.sh && nohup /tmp/aidoc/software/install.sh > install.log 2>&1", Sudo: true})
	}
	m, err := h.tasks.Start(ctx.Request.Context(), "", g)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "创建任务失败")
		return
	}
	response.Ok(ctx, m)
}

// Tasks 返回任务列表。
func (h *SoftwareInstallHandler) Tasks(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	data, err := h.tasks.ListLastWeek(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	filtered := make([]map[string]any, 0, len(data))
	for _, t := range data {
		if t.Type == "software_install" {
			filtered = append(filtered, map[string]any{"task_id": t.TaskID, "type": t.Type, "status": t.Status, "created_at": t.CreatedAt})
		}
	}
	total := len(filtered)
	ctx.Header("X-Total-Count", strconv.Itoa(total))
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

// Task 返回单个任务。
func (h *SoftwareInstallHandler) Task(ctx *gin.Context) {
	id := ctx.Param("task_id")
	m, tgts, err := h.tasks.Get(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "任务不存在")
		return
	}
	response.Ok(ctx, gin.H{"task": m, "targets": tgts})
}

// Cancel 取消任务。
func (h *SoftwareInstallHandler) Cancel(ctx *gin.Context) {
	if err := h.tasks.Cancel(ctx.Request.Context(), ctx.Param("task_id")); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "任务不存在或已结束")
		return
	}
	response.Ok(ctx, "任务已取消")
}

// Retry 重试任务。
func (h *SoftwareInstallHandler) Retry(ctx *gin.Context) {
	var body struct {
		Servers []string `json:"servers"`
	}
	_ = ctx.ShouldBindJSON(&body)
	if err := h.tasks.Retry(ctx.Request.Context(), ctx.Param("task_id"), body.Servers); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "重试失败")
		return
	}
	response.Ok(ctx, "重试已触发")
}

// Templates 返回模板。
func (h *SoftwareInstallHandler) Templates(ctx *gin.Context) {
	response.Ok(ctx, gin.H{"templates": map[string]any{"system": []map[string]any{{"name": "htop", "description": "系统监控工具", "category": "monitoring"}, {"name": "vim", "description": "文本编辑器", "category": "editor"}}}})
}
