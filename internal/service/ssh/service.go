package ssh

import (
	"aidoc-backend/internal/pkg/celery"
	"aidoc-backend/internal/pkg/logger"
	"encoding/json"
	"time"

	"go.uber.org/zap"
)

// Service SSH 服务
type Service struct {
	client *celery.Client
	log    *zap.Logger
}

// NewService 创建新的 SSH 服务实例
func NewService(client *celery.Client) *Service {
	return &Service{
		client: client,
		log:    logger.L(),
	}
}

// ExecuteSSHRequest 执行 SSH 命令请求
type ExecuteSSHRequest struct {
	ProxyHost     string        `json:"proxy_host"`
	ProxyPort     int           `json:"proxy_port"`
	ProxyUser     string        `json:"proxy_user"`
	ProxyPassword string        `json:"proxy_password"`
	Targets       []TargetHost  `json:"targets"`
	Commands      []string      `json:"commands"`
	Timeout       time.Duration `json:"timeout"`
	SaveLog       bool          `json:"save_log,omitempty"`
}

// UploadRequest 文件上传请求
type UploadRequest struct {
	ProxyHost     string        `json:"proxy_host"`
	ProxyPort     int           `json:"proxy_port"`
	ProxyUser     string        `json:"proxy_user"`
	ProxyPassword string        `json:"proxy_password"`
	Targets       []TargetHost  `json:"targets"`
	LocalPath     string        `json:"local_path"`
	RemotePath    string        `json:"remote_path"`
	Timeout       time.Duration `json:"timeout"`
	SaveLog       bool          `json:"save_log,omitempty"`
}

// TargetHost 目标主机信息
type TargetHost struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// TaskResponse 任务响应
type TaskResponse struct {
	TaskID  string `json:"task_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// TaskResult 任务执行结果
type TaskResult struct {
	TaskID        string       `json:"task_id"`
	Status        string       `json:"status"`
	Results       []HostResult `json:"results"`
	Progress      float64      `json:"progress,omitempty"`
	StartTime     string       `json:"start_time,omitempty"`
	EstimatedTime string       `json:"estimated_time,omitempty"`
	ElapsedTime   string       `json:"elapsed_time,omitempty"`
	Message       string       `json:"message,omitempty"`
}

// HostResult 主机执行结果
type HostResult struct {
	Name          string   `json:"name"`
	Host          string   `json:"host"`
	Success       bool     `json:"success"`
	Stdout        string   `json:"stdout"`
	Stderr        string   `json:"stderr"`
	ExitCode      int      `json:"exit_code"`
	Error         string   `json:"error,omitempty"`
	UploadedFiles []string `json:"uploaded_files,omitempty"`
	FailedFiles   []string `json:"failed_files,omitempty"`
}

// ExecuteSSH 执行 SSH 命令
func (s *Service) ExecuteSSH(req ExecuteSSHRequest) (*TaskResponse, error) {
	if s.client == nil {
		s.log.Error("Celery 客户端未初始化")
		return &TaskResponse{
			Status:  "ERROR",
			Message: "Celery 客户端未初始化",
		}, nil
	}

	s.log.Info("开始执行 SSH 命令",
		zap.Int("target_count", len(req.Targets)),
		zap.Int("command_count", len(req.Commands)),
		zap.Bool("save_log", req.SaveLog),
		zap.Duration("timeout", req.Timeout),
	)

	// 将请求转换为 JSON
	reqJSON, err := json.Marshal(req)
	if err != nil {
		s.log.Error("请求序列化失败", zap.Error(err))
		return &TaskResponse{
			Status:  "ERROR",
			Message: "请求序列化失败",
		}, err
	}

	// 发送任务到 Celery
	taskResult, err := s.client.Delay("tasks.execute_ssh", string(reqJSON))
	if err != nil {
		s.log.Error("任务发送失败", zap.Error(err))
		return &TaskResponse{
			Status:  "ERROR",
			Message: "任务发送失败",
		}, err
	}

	s.log.Info("SSH 命令任务已提交",
		zap.String("task_id", taskResult.GetTaskID()),
		zap.Bool("save_log", req.SaveLog),
	)

	return &TaskResponse{
		TaskID:  taskResult.GetTaskID(),
		Status:  "PENDING",
		Message: "任务已提交",
	}, nil
}

// QuerySSH 查询 SSH 任务执行结果
func (s *Service) QuerySSH(taskID string) (*TaskResult, error) {
	if s.client == nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "Celery 客户端未初始化",
		}, nil
	}

	// 直接从Redis获取任务结果，绕过gocelery的限制
	resultMap, err := s.client.GetTaskResultFromRedis(taskID)
	if err != nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "获取任务结果失败: " + err.Error(),
		}, err
	}

	// 获取任务状态
	status, ok := resultMap["status"].(string)
	if !ok {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "无法获取任务状态",
		}, nil
	}

	// 如果任务还在执行中，返回相应状态
	if status == "PENDING" {
		return &TaskResult{
			TaskID:   taskID,
			Status:   "PENDING",
			Message:  "任务正在等待处理",
			Progress: 0.0,
		}, nil
	}

	if status == "STARTED" {
		return &TaskResult{
			TaskID:   taskID,
			Status:   "STARTED",
			Message:  "任务正在执行中",
			Progress: 50.0,
		}, nil
	}

	if status == "RETRY" {
		return &TaskResult{
			TaskID:   taskID,
			Status:   "RETRY",
			Message:  "任务正在重试",
			Progress: 25.0,
		}, nil
	}

	if status == "FAILURE" {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "任务执行失败",
		}, nil
	}

	// 解析任务结果
	taskResult := &TaskResult{
		TaskID: taskID,
		Status: status,
	}

	// 获取实际结果数据
	resultData, exists := resultMap["result"]
	if !exists {
		taskResult.Message = "任务执行完成，但没有结果数据"
		return taskResult, nil
	}

	// 尝试将结果转换为 map
	resultMapFinal, ok := resultData.(map[string]interface{})
	if !ok {
		// 尝试将resultData作为字节数组解析
		resultBytes, ok := resultData.(string)
		if ok {
			var parsedResult map[string]interface{}
			if err := json.Unmarshal([]byte(resultBytes), &parsedResult); err != nil {
				return &TaskResult{
					TaskID:  taskID,
					Status:  "ERROR",
					Message: "任务结果格式错误",
				}, nil
			}
			resultMapFinal = parsedResult
		} else {
			return &TaskResult{
				TaskID:  taskID,
				Status:  "ERROR",
				Message: "任务结果格式错误",
			}, nil
		}
	}

	// 检查任务状态
	taskStatus, ok := resultMapFinal["status"].(string)
	if ok && taskStatus == "error" {
		taskResult.Status = "ERROR"
		taskResult.Message = "任务执行失败"
		if errorMsg, ok := resultMapFinal["message"].(string); ok {
			taskResult.Message += ": " + errorMsg
		}
		return taskResult, nil
	}

	// 解析结果列表
	results, ok := resultMapFinal["results"].([]interface{})
	if !ok {
		// 再次尝试，因为JSON解析后类型可能不同
		if resultsMap, ok := resultMapFinal["results"].([]map[string]interface{}); ok {
			// 转换为[]interface{}
			results = make([]interface{}, len(resultsMap))
			for i, v := range resultsMap {
				results[i] = v
			}
		} else {
			taskResult.Message = "任务执行完成，但没有结果数据"
			return taskResult, nil
		}
	}

	// 转换结果列表
	hostResults := make([]HostResult, 0, len(results))
	for _, r := range results {
		hostResultMap, ok := r.(map[string]interface{})
		if !ok {
			continue
		}

		hostResult := HostResult{
			Name:   getStringValue(hostResultMap, "name"),
			Host:   getStringValue(hostResultMap, "host"),
			Stdout: getStringValue(hostResultMap, "stdout"),
			Stderr: getStringValue(hostResultMap, "stderr"),
			Error:  getStringValue(hostResultMap, "error"),
		}

		if success, ok := hostResultMap["success"].(bool); ok {
			hostResult.Success = success
		}

		if exitCode, ok := hostResultMap["exit_code"].(float64); ok {
			hostResult.ExitCode = int(exitCode)
		}

		if uploadedFiles, ok := hostResultMap["uploaded_files"].([]interface{}); ok {
			hostResult.UploadedFiles = make([]string, 0, len(uploadedFiles))
			for _, file := range uploadedFiles {
				if fileStr, ok := file.(string); ok {
					hostResult.UploadedFiles = append(hostResult.UploadedFiles, fileStr)
				}
			}
		}

		if failedFiles, ok := hostResultMap["failed_files"].([]interface{}); ok {
			hostResult.FailedFiles = make([]string, 0, len(failedFiles))
			for _, file := range failedFiles {
				if fileStr, ok := file.(string); ok {
					hostResult.FailedFiles = append(hostResult.FailedFiles, fileStr)
				}
			}
		}

		hostResults = append(hostResults, hostResult)
	}

	taskResult.Results = hostResults
	taskResult.Message = "任务执行成功"
	return taskResult, nil
}

// UploadFile 上传文件
func (s *Service) UploadFile(req UploadRequest) (*TaskResponse, error) {
	if s.client == nil {
		s.log.Error("Celery 客户端未初始化")
		return &TaskResponse{
			Status:  "ERROR",
			Message: "Celery 客户端未初始化",
		}, nil
	}

	s.log.Info("开始上传文件",
		zap.Int("target_count", len(req.Targets)),
		zap.String("local_path", req.LocalPath),
		zap.String("remote_path", req.RemotePath),
		zap.Bool("save_log", req.SaveLog),
		zap.Duration("timeout", req.Timeout),
	)

	// 将请求转换为 JSON
	reqJSON, err := json.Marshal(req)
	if err != nil {
		s.log.Error("请求序列化失败", zap.Error(err))
		return &TaskResponse{
			Status:  "ERROR",
			Message: "请求序列化失败",
		}, err
	}

	// 发送任务到 Celery
	taskResult, err := s.client.Delay("tasks.upload_file", string(reqJSON))
	if err != nil {
		s.log.Error("任务发送失败", zap.Error(err))
		return &TaskResponse{
			Status:  "ERROR",
			Message: "任务发送失败",
		}, err
	}

	s.log.Info("文件上传任务已提交",
		zap.String("task_id", taskResult.GetTaskID()),
		zap.Bool("save_log", req.SaveLog),
	)

	return &TaskResponse{
		TaskID:  taskResult.GetTaskID(),
		Status:  "PENDING",
		Message: "上传任务已提交",
	}, nil
}

// QueryUpload 查询文件上传任务执行结果
func (s *Service) QueryUpload(taskID string) (*TaskResult, error) {
	if s.client == nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "Celery 客户端未初始化",
		}, nil
	}

	// 获取任务异步结果
	asyncResult, err := s.client.GetAsyncResult(taskID)
	if err != nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "获取任务结果失败: " + err.Error(),
		}, err
	}

	// 获取任务状态
	taskState, err := asyncResult.GetTaskState()
	if err != nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "获取任务状态失败: " + err.Error(),
		}, err
	}

	// 如果任务还在执行中，返回 PENDING 状态
	if taskState == "PENDING" {
		return &TaskResult{
			TaskID:   taskID,
			Status:   "PENDING",
			Message:  "任务正在等待处理",
			Progress: 0.0,
		}, nil
	}

	if taskState == "STARTED" {
		return &TaskResult{
			TaskID:   taskID,
			Status:   "STARTED",
			Message:  "任务正在执行中",
			Progress: 50.0,
		}, nil
	}

	// 获取任务结果
	result, err := asyncResult.Get()
	if err != nil {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "获取任务结果失败: " + err.Error(),
		}, err
	}

	// 解析任务结果
	taskResult := &TaskResult{
		TaskID: taskID,
		Status: "SUCCESS",
	}

	// 尝试将结果转换为 map
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		return &TaskResult{
			TaskID:  taskID,
			Status:  "ERROR",
			Message: "任务结果格式错误",
		}, nil
	}

	// 检查任务状态
	status, ok := resultMap["status"].(string)
	if ok && status == "error" {
		taskResult.Status = "ERROR"
		taskResult.Message = "任务执行失败"
		if errorMsg, ok := resultMap["error"].(string); ok {
			taskResult.Message += ": " + errorMsg
		}
		return taskResult, nil
	}

	// 解析结果列表
	results, ok := resultMap["results"].([]interface{})
	if !ok {
		taskResult.Message = "任务执行完成，但没有结果数据"
		return taskResult, nil
	}

	// 转换结果列表
	hostResults := make([]HostResult, 0, len(results))
	for _, r := range results {
		hostResultMap, ok := r.(map[string]interface{})
		if !ok {
			continue
		}

		hostResult := HostResult{
			Name:   getStringValue(hostResultMap, "name"),
			Host:   getStringValue(hostResultMap, "host"),
			Stdout: getStringValue(hostResultMap, "stdout"),
			Stderr: getStringValue(hostResultMap, "stderr"),
			Error:  getStringValue(hostResultMap, "error"),
		}

		if success, ok := hostResultMap["success"].(bool); ok {
			hostResult.Success = success
		}

		if exitCode, ok := hostResultMap["exit_code"].(float64); ok {
			hostResult.ExitCode = int(exitCode)
		}

		if uploadedFiles, ok := hostResultMap["uploaded_files"].([]interface{}); ok {
			hostResult.UploadedFiles = make([]string, 0, len(uploadedFiles))
			for _, file := range uploadedFiles {
				if fileStr, ok := file.(string); ok {
					hostResult.UploadedFiles = append(hostResult.UploadedFiles, fileStr)
				}
			}
		}

		if failedFiles, ok := hostResultMap["failed_files"].([]interface{}); ok {
			hostResult.FailedFiles = make([]string, 0, len(failedFiles))
			for _, file := range failedFiles {
				if fileStr, ok := file.(string); ok {
					hostResult.FailedFiles = append(hostResult.FailedFiles, fileStr)
				}
			}
		}

		hostResults = append(hostResults, hostResult)
	}

	taskResult.Results = hostResults
	taskResult.Message = "任务执行成功"
	return taskResult, nil
}

// getStringValue 从 map 中获取字符串值
func getStringValue(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
