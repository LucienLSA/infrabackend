package tasks

import (
	dsl "aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/response"
	repo "aidoc-backend/internal/repo/tasks"
	svctasks "aidoc-backend/internal/service/tasks"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
	"time"
)

type RestHandler struct{ svc *svctasks.Service }

func NewRestHandler(s *svctasks.Service) *RestHandler { return &RestHandler{svc: s} }

func (h *Handler) Start(ctx *gin.Context) {
	var req dsl.GenericTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	user := ""
	b := ctx.GetHeader("X-User-ID")
	if strings.TrimSpace(b) != "" {
		user = strings.TrimSpace(b)
	}
	m, err := h.svc.Start(ctx.Request.Context(), user, req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "创建任务失败")
		return
	}
	response.Ok(ctx, m)
}

func (h *Handler) List(ctx *gin.Context) {
	page, _ := strconv.Atoi(strings.TrimSpace(ctx.Query("page")))
	size, _ := strconv.Atoi(strings.TrimSpace(ctx.Query("page_size")))
	typ := strings.TrimSpace(ctx.Query("type"))
	name := strings.TrimSpace(ctx.Query("name"))
	startedBy := strings.TrimSpace(ctx.Query("started_by"))
	status := strings.TrimSpace(ctx.Query("status"))
	var from, to time.Time
	if fs := strings.TrimSpace(ctx.Query("from")); fs != "" {
		if t, err := time.Parse(time.RFC3339, fs); err == nil {
			from = t
		}
	}
	if ts := strings.TrimSpace(ctx.Query("to")); ts != "" {
		if t, err := time.Parse(time.RFC3339, ts); err == nil {
			to = t
		}
	}
	opt := repo.ListOptions{Type: typ, Name: name, StartedBy: startedBy, Status: status, From: from, To: to, Page: page, Size: size}
	list, total, err := h.svc.ListWithFilters(ctx.Request.Context(), opt)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	ctx.Header("X-Total-Count", strconv.FormatInt(total, 10))
	response.Ok(ctx, gin.H{"tasks": list})
}

func (h *Handler) Get(ctx *gin.Context) {
	id := ctx.Param("task_id")
	m, tgts, err := h.svc.Get(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, gin.H{"task": m, "targets": tgts})
}

func (h *Handler) Cancel(ctx *gin.Context) {
	if err := h.svc.Cancel(ctx.Request.Context(), ctx.Param("task_id")); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "取消失败")
		return
	}
	response.Ok(ctx, "任务已取消")
}

func (h *Handler) Retry(ctx *gin.Context) {
	var body struct {
		Targets []string `json:"targets"`
	}
	_ = ctx.ShouldBindJSON(&body)
	if err := h.svc.Retry(ctx.Request.Context(), ctx.Param("task_id"), body.Targets); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "重试失败")
		return
	}
	response.Ok(ctx, "重试已触发")
}

func (h *Handler) Templates(ctx *gin.Context) {
	out := []map[string]any{
		{"category": "software", "name": "apt-install", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "APT 安装", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{Parallel: true, TimeoutSec: 30, Retry: 1, RetryIntervalSec: 3}, Proxy: &dsl.Proxy{IP: "<jump_ip>", Port: 22, Username: "<jump_user>", Password: "<jump_pwd>"}, Steps: []dsl.Step{{Run: "apt-get update -y || true", Sudo: true}, {Run: "apt-get install -y <pkg>", Sudo: true}}}},
		{"category": "software", "name": "yum-install", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "YUM 安装", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{Parallel: true, TimeoutSec: 30, Retry: 1, RetryIntervalSec: 3}, Steps: []dsl.Step{{Run: "yum makecache || true", Sudo: true}, {Run: "yum install -y <pkg>", Sudo: true}}}},
		{"category": "utility", "name": "上传并运行脚本", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "上传并运行脚本", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{TimeoutSec: 30, Retry: 1, RetryIntervalSec: 3}, Steps: []dsl.Step{{UploadPath: "/tmp/aidoc/script.sh", UploadData: "#!/usr/bin/env bash\necho hello"}, {Run: "chmod +x /tmp/aidoc/script.sh && /tmp/aidoc/script.sh"}}}},
		{"category": "utility", "name": "cd-and-run", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "切换目录并执行", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{TimeoutSec: 30, Retry: 0}, Steps: []dsl.Step{{CD: "/tmp/aidoc"}, {Run: "ls -la"}}}},
		{"category": "diagnose", "name": "ssh-echo", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "SSH 连通性测试", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{Parallel: false, TimeoutSec: 30}, Proxy: &dsl.Proxy{IP: "<jump_ip>", Port: 22, Username: "<jump_user>", Password: "<jump_pwd>"}, Steps: []dsl.Step{{Run: "echo hello"}}}},
		{"category": "diagnose", "name": "sys-info", "dsl": dsl.GenericTaskRequest{Type: "generic_exec", Name: "采集系统信息", Targets: []dsl.Target{{IP: "<ip>", Port: 22, Username: "<user>", Password: "<pwd>"}}, Options: dsl.Options{Parallel: true, TimeoutSec: 30}, Steps: []dsl.Step{{UploadPath: "/tmp/aidoc/sysinfo.sh", UploadData: "#!/usr/bin/env bash\nset -e\nmkdir -p /tmp/aidoc\n{ echo '=== HOSTNAMECTL ==='; hostnamectl || true; echo; echo '=== OS-RELEASE ==='; cat /etc/os-release || true; echo; echo '=== UNAME -A ==='; uname -a || true; echo; echo '=== LSCPU ==='; lscpu || true; echo; echo '=== LSB_RELEASE -A ==='; lsb_release -a || true; echo; echo '=== LSBLK ==='; lsblk || true; } > /tmp/aidoc/sysinfo.txt"}, {Run: "chmod +x /tmp/aidoc/sysinfo.sh && bash /tmp/aidoc/sysinfo.sh", Sudo: true}}}},
	}
	response.Ok(ctx, gin.H{"templates": out})
}

func (h *Handler) HardDelete(ctx *gin.Context) {
	id := ctx.Param("task_id")
	if id == "" {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "参数错误")
		return
	}
	if err := h.svc.HardDelete(ctx.Request.Context(), id); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "删除失败")
		return
	}
	response.Ok(ctx, gin.H{"deleted": id})
}

func (h *Handler) TargetsList(ctx *gin.Context) {
	id := ctx.Param("task_id")
	list, err := h.svc.Targets(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, gin.H{"targets": list})
}

func (h *Handler) TargetDelete(ctx *gin.Context) {
	id := ctx.Param("task_id")
	ip := ctx.Param("server_ip")
	if err := h.svc.TargetDelete(ctx.Request.Context(), id, ip); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "删除失败")
		return
	}
	response.Ok(ctx, gin.H{"deleted": gin.H{"task_id": id, "server_ip": ip}})
}

func (h *Handler) TargetGet(ctx *gin.Context) {
	id := ctx.Param("task_id")
	ip := ctx.Param("server_ip")
	tgt, err := h.svc.TargetGet(ctx.Request.Context(), id, ip)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, tgt)
}

func (h *Handler) LogsByTask(ctx *gin.Context) {
	id := ctx.Param("task_id")
	list, err := h.svc.LogsByTask(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, gin.H{"logs": list})
}

func (h *Handler) LogsByTaskAndIP(ctx *gin.Context) {
	id := ctx.Param("task_id")
	ip := ctx.Param("server_ip")
	list, err := h.svc.LogsByTaskAndIP(ctx.Request.Context(), id, ip)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "查询失败")
		return
	}
	response.Ok(ctx, gin.H{"logs": list})
}
