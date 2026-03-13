package celery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/celery"
	celerypkg "aidoc-backend/internal/pkg/celery"
)

// Service 定义Celery业务逻辑接口
type Service interface {
	CallTask(req celery.CallTaskRequest) (*celery.CallTaskResponse, error)
	CallTaskAsync(req celery.CallTaskRequest) (*celery.CallTaskResponse, error)
	GetTaskStatus(req celery.GetTaskStatusRequest) (*celery.GetTaskStatusResponse, error)
	RevokeTask(req celery.RevokeTaskRequest) (*celery.RevokeTaskResponse, error)
	StartWorker() (*celery.CeleryActionResponse, error)
	StopWorker() (*celery.CeleryActionResponse, error)
	GetWorkerStatus() (*celery.CeleryActionResponse, error)

	// SSH Task Methods
	ExecuteSSHCommand(req celery.SSHRequest) (*celery.SSHResponse, error)
	UploadFile(req celery.UploadFileRequest) (*celery.UploadFileResponse, error)
}

// service 实现Celery业务逻辑接口
type service struct {
	client    *celerypkg.Client
	workerPID int
	workerCmd *exec.Cmd
}

// NewService 创建Celery业务逻辑实例
func NewService(client *celerypkg.Client) Service {
	return &service{client: client}
}

// CallTask 调用 Python Celery 任务
func (s *service) CallTask(req celery.CallTaskRequest) (*celery.CallTaskResponse, error) {
	if s.client == nil {
		return nil, nil
	}

	result, err := s.client.Delay(req.TaskName, req.Args...)
	if err != nil {
		return nil, err
	}

	if req.Timeout > 0 {
		timeout := time.Duration(req.Timeout) * time.Second
		taskResult, err := result.GetWithTimeout(timeout)
		if err != nil {
			return nil, err
		}

		return &celery.CallTaskResponse{
			TaskID: result.State(),
			Result: taskResult,
			Status: "SUCCESS",
		}, nil
	}

	return &celery.CallTaskResponse{
		TaskID: result.State(),
		Status: "PENDING",
	}, nil
}

// CallTaskAsync 异步调用 Python Celery 任务（不等待结果）
func (s *service) CallTaskAsync(req celery.CallTaskRequest) (*celery.CallTaskResponse, error) {
	if s.client == nil {
		return nil, nil
	}

	result, err := s.client.Delay(req.TaskName, req.Args...)
	if err != nil {
		return nil, err
	}

	return &celery.CallTaskResponse{
		TaskID: result.State(),
		Status: "PENDING",
	}, nil
}

// GetTaskStatus 获取任务状态
func (s *service) GetTaskStatus(req celery.GetTaskStatusRequest) (*celery.GetTaskStatusResponse, error) {
	if s.client == nil {
		return nil, nil
	}

	result, err := s.client.GetAsyncResult(req.TaskID)
	if err != nil {
		return nil, err
	}

	status, err := result.GetTaskState()
	if err != nil {
		status = "PENDING"
	}

	return &celery.GetTaskStatusResponse{
		TaskID: req.TaskID,
		Status: status,
		Result: nil,
	}, nil
}

// RevokeTask 终止任务
func (s *service) RevokeTask(req celery.RevokeTaskRequest) (*celery.RevokeTaskResponse, error) {
	if s.client == nil {
		return nil, nil
	}

	err := s.client.Revoke(req.TaskID)
	if err != nil {
		return nil, err
	}

	return &celery.RevokeTaskResponse{
		TaskID:  req.TaskID,
		Status:  "success",
		Message: "任务终止成功",
	}, nil
}

// StartWorker 启动 Celery Worker
func (s *service) StartWorker() (*celery.CeleryActionResponse, error) {
	// 检查是否已经有 worker 运行
	cmd := exec.Command("bash", "-c", "ps aux | grep 'python3 -m celery -A python_celery_tasks worker' | grep -v grep")
	output, err := cmd.Output()
	if err == nil && strings.TrimSpace(string(output)) != "" {
		// 已经有 Celery Worker 进程在运行
		return &celery.CeleryActionResponse{
			Status:  "error",
			Message: "Celery Worker 已经在运行",
		}, nil
	}

	// 启动 Celery Worker，使用 --detach 选项
	cmd = exec.Command("/home/ubuntu/aidoc-backend/.venv/bin/celery", "-A", "python_celery_tasks", "worker", "--loglevel=info", "--detach")
	cmd.Dir = "/home/ubuntu/aidoc-backend/scripts/test-celery"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		return nil, err
	}

	// 等待进程启动
	time.Sleep(3 * time.Second)

	// 查找 Celery Worker 进程
	cmd = exec.Command("bash", "-c", "ps aux | grep 'python3 -m celery -A python_celery_tasks worker' | grep -v grep | head -1 | awk '{print $2}'")
	output, err = cmd.Output()
	if err != nil || strings.TrimSpace(string(output)) == "" {
		// 无法找到 Celery Worker 进程
		return nil, fmt.Errorf("无法启动 Celery Worker 进程")
	}

	// 记录进程信息
	pidStr := strings.TrimSpace(string(output))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return nil, err
	}

	// 保存进程信息
	s.workerPID = pid

	return &celery.CeleryActionResponse{
		Status:  "success",
		Message: "Celery Worker 启动成功",
		PID:     pid,
	}, nil
}

// StopWorker 停止 Celery Worker
func (s *service) StopWorker() (*celery.CeleryActionResponse, error) {
	// 使用 pkill 命令强制停止所有 Celery 进程
	cmd := exec.Command("bash", "-c", "pkill -9 -f 'celery'")
	err := cmd.Run()

	// 等待进程退出
	time.Sleep(3 * time.Second)

	// 验证所有进程是否已经停止
	cmd = exec.Command("bash", "-c", "ps aux | grep 'celery' | grep -v grep | wc -l")
	output, err := cmd.Output()
	if err == nil && strings.TrimSpace(string(output)) != "0" {
		// 仍然有进程在运行，尝试更强制的方法
		cmd := exec.Command("bash", "-c", "ps aux | grep 'celery' | grep -v grep | awk '{print $2}' | xargs kill -9")
		cmd.Run()
		// 等待进程退出
		time.Sleep(2 * time.Second)
	}

	// 清空进程信息
	pid := s.workerPID
	s.workerPID = 0
	s.workerCmd = nil

	return &celery.CeleryActionResponse{
		Status:  "success",
		Message: "Celery Worker 停止成功",
		PID:     pid,
	}, nil
}

// GetWorkerStatus 获取 Celery Worker 状态
func (s *service) GetWorkerStatus() (*celery.CeleryActionResponse, error) {
	// 检查是否有 Celery Worker 进程在运行
	cmd := exec.Command("bash", "-c", "ps aux | grep 'celery' | grep -v grep | wc -l")
	output, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(output)) == "0" {
		// 没有 Celery Worker 进程在运行，清空信息
		s.workerPID = 0
		s.workerCmd = nil
		return &celery.CeleryActionResponse{
			Status:  "stopped",
			Message: "Celery Worker 未在运行",
		}, nil
	}

	// 有 Celery Worker 进程在运行
	return &celery.CeleryActionResponse{
		Status:  "running",
		Message: "Celery Worker 正在运行",
		PID:     s.workerPID,
	}, nil
}

// ExecuteSSHCommand executes SSH commands via Celery task
func (s *service) ExecuteSSHCommand(req celery.SSHRequest) (*celery.SSHResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("Celery client not initialized")
	}

	// Convert request to JSON string to pass as argument to Python task
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal SSH request: %w", err)
	}

	// Call the execute_ssh task
	result, err := s.client.Delay("tasks.execute_ssh", string(reqJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to submit SSH task: %w", err)
	}

	// Wait for the task to complete (with timeout)
	taskResult, err := result.GetWithTimeout(time.Duration(req.Timeout) * time.Second)
	if err != nil {
		return &celery.SSHResponse{
			TaskID: result.State(),
			Status: "ERROR",
			Error:  err.Error(),
		}, nil
	}

	return &celery.SSHResponse{
		TaskID:  result.State(),
		Status:  "SUCCESS",
		Results: taskResult,
	}, nil
}

// UploadFile uploads files via SSH using Celery task
func (s *service) UploadFile(req celery.UploadFileRequest) (*celery.UploadFileResponse, error) {
	if s.client == nil {
		return nil, fmt.Errorf("Celery client not initialized")
	}

	// Convert request to JSON string to pass as argument to Python task
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal upload request: %w", err)
	}

	// Call the upload_file task
	result, err := s.client.Delay("tasks.upload_file", string(reqJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to submit upload task: %w", err)
	}

	// Wait for the task to complete (with timeout)
	taskResult, err := result.GetWithTimeout(time.Duration(req.Timeout) * time.Second)
	if err != nil {
		return &celery.UploadFileResponse{
			TaskID: result.State(),
			Status: "ERROR",
			Error:  err.Error(),
		}, nil
	}

	return &celery.UploadFileResponse{
		TaskID:  result.State(),
		Status:  "SUCCESS",
		Results: taskResult,
	}, nil
}
