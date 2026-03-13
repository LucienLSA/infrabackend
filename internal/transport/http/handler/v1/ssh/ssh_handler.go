package ssh

import (
	"aidoc-backend/internal/service/ssh"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// SSHHandler SSH 处理器
type SSHHandler struct {
	service *ssh.Service
}

// NewSSHHandler 创建新的 SSH 处理器实例
func NewSSHHandler(service *ssh.Service) *SSHHandler {
	return &SSHHandler{
		service: service,
	}
}

// ExecuteSSH 执行 SSH 命令
// @Summary 执行 SSH 命令
// @Description 在多台服务器上执行 SSH 命令
// @Tags SSH
// @Accept json
// @Produce json
// @Param request body ssh.ExecuteSSHRequest true "执行 SSH 命令请求"
// @Success 200 {object} ssh.TaskResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ssh/task [post]
func (h *SSHHandler) ExecuteSSH(c *gin.Context) {
	var req struct {
		ProxyHost     string           `json:"proxy_host"`
		ProxyPort     int              `json:"proxy_port"`
		ProxyUser     string           `json:"proxy_user"`
		ProxyPassword string           `json:"proxy_password"`
		Targets       []ssh.TargetHost `json:"targets"`
		Commands      []string         `json:"commands"`
		Timeout       int              `json:"timeout"`
		SaveLog       bool             `json:"save_log,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求参数",
			"details": err.Error(),
			"code":    "INVALID_REQUEST",
		})
		return
	}

	// 验证必需参数
	if len(req.Targets) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "目标主机列表不能为空",
			"details": "至少需要指定一个目标主机",
			"code":    "MISSING_TARGETS",
		})
		return
	}

	if len(req.Commands) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "命令列表不能为空",
			"details": "至少需要指定一个要执行的命令",
			"code":    "MISSING_COMMANDS",
		})
		return
	}

	// 转换超时时间
	timeout := time.Duration(req.Timeout) * time.Second
	if timeout == 0 {
		timeout = 120 * time.Second // 默认 2 分钟
	}

	// 构建执行请求
	executeReq := ssh.ExecuteSSHRequest{
		ProxyHost:     req.ProxyHost,
		ProxyPort:     req.ProxyPort,
		ProxyUser:     req.ProxyUser,
		ProxyPassword: req.ProxyPassword,
		Targets:       req.Targets,
		Commands:      req.Commands,
		Timeout:       timeout,
		SaveLog:       req.SaveLog,
	}

	// 调用服务执行命令
	resp, err := h.service.ExecuteSSH(executeReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// QuerySSH 查询 SSH 任务执行结果
// @Summary 查询 SSH 任务执行结果
// @Description 查询 SSH 命令执行的结果
// @Tags SSH
// @Accept json
// @Produce json
// @Param task_id path string true "任务 ID"
// @Success 200 {object} ssh.TaskResult
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ssh/task/{task_id} [get]
func (h *SSHHandler) QuerySSH(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "任务 ID 不能为空"})
		return
	}

	// 调用服务查询结果
	result, err := h.service.QuerySSH(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// UploadFile 上传文件
// @Summary 上传文件
// @Description 上传文件到多台服务器
// @Tags SSH
// @Accept json
// @Produce json
// @Param request body ssh.UploadRequest true "文件上传请求"
// @Success 200 {object} ssh.TaskResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ssh/upload [post]
func (h *SSHHandler) UploadFile(c *gin.Context) {
	var req struct {
		ProxyHost     string           `json:"proxy_host"`
		ProxyPort     int              `json:"proxy_port"`
		ProxyUser     string           `json:"proxy_user"`
		ProxyPassword string           `json:"proxy_password"`
		Targets       []ssh.TargetHost `json:"targets"`
		LocalPath     string           `json:"local_path"`
		RemotePath    string           `json:"remote_path"`
		Timeout       int              `json:"timeout"`
		SaveLog       bool             `json:"save_log,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求参数",
			"details": err.Error(),
			"code":    "INVALID_REQUEST",
		})
		return
	}

	// 验证必需参数
	if len(req.Targets) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "目标主机列表不能为空",
			"details": "至少需要指定一个目标主机",
			"code":    "MISSING_TARGETS",
		})
		return
	}

	if req.LocalPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "本地文件路径不能为空",
			"details": "请指定要上传的本地文件路径",
			"code":    "MISSING_LOCAL_PATH",
		})
		return
	}

	if req.RemotePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "远程文件路径不能为空",
			"details": "请指定目标服务器上的文件路径",
			"code":    "MISSING_REMOTE_PATH",
		})
		return
	}

	// 转换超时时间
	timeout := time.Duration(req.Timeout) * time.Second
	if timeout == 0 {
		timeout = 300 * time.Second // 默认 5 分钟
	}

	// 构建上传请求
	uploadReq := ssh.UploadRequest{
		ProxyHost:     req.ProxyHost,
		ProxyPort:     req.ProxyPort,
		ProxyUser:     req.ProxyUser,
		ProxyPassword: req.ProxyPassword,
		Targets:       req.Targets,
		LocalPath:     req.LocalPath,
		RemotePath:    req.RemotePath,
		Timeout:       timeout,
		SaveLog:       req.SaveLog,
	}

	// 调用服务上传文件
	resp, err := h.service.UploadFile(uploadReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// QueryUpload 查询文件上传任务执行结果
// @Summary 查询文件上传任务执行结果
// @Description 查询文件上传任务的执行结果
// @Tags SSH
// @Accept json
// @Produce json
// @Param task_id path string true "任务 ID"
// @Success 200 {object} ssh.TaskResult
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /ssh/upload/{task_id} [get]
func (h *SSHHandler) QueryUpload(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "任务 ID 不能为空"})
		return
	}

	// 调用服务查询结果
	result, err := h.service.QueryUpload(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
