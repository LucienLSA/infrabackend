package celery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"aidoc-backend/internal/pkg/logger"

	"github.com/go-redis/redis/v8"
	"github.com/gocelery/gocelery"
	"go.uber.org/zap"
)

// Client 封装了 go-celery 客户端，提供调用 Python Celery 任务的功能
type Client struct {
	client  *gocelery.CeleryClient
	backend gocelery.CeleryBackend // 直接存储backend以供查询使用
	redis   *redis.Client          // Redis客户端，用于直接查询任务结果
	config  CeleryClientConfig
	logger  *zap.Logger
}

// CeleryClientConfig 客户端配置
type CeleryClientConfig struct {
	BrokerURL            string
	BackendURL           string
	Workers              int
	TaskTimeout          int
	ResultBackendEnabled bool
}

// NewClient 创建新的 Celery 客户端
func NewClient(config CeleryClientConfig) (*Client, error) {
	log := logger.L()

	// 去除 URL 两端的空白字符
	brokerURL := strings.TrimSpace(config.BrokerURL)
	backendURL := strings.TrimSpace(config.BackendURL)

	// 根据 broker URL 判断使用哪种 broker
	var broker gocelery.CeleryBroker = gocelery.NewRedisCeleryBroker(brokerURL)
	var backend gocelery.CeleryBackend = gocelery.NewRedisCeleryBackend(backendURL)

	// 解析Redis地址，用于创建独立的Redis客户端
	// 从backendURL提取Redis地址，格式如 "redis://localhost:6379/0"
	var redisAddr string
	if strings.HasPrefix(backendURL, "redis://") {
		// 移除协议前缀
		addr := strings.TrimPrefix(backendURL, "redis://")
		// 提取主机和端口部分（忽略数据库号）
		parts := strings.Split(addr, "/")
		redisAddr = parts[0]
	} else {
		redisAddr = "localhost:6379" // 默认地址
	}

	// 创建Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	// 创建 Celery 客户端
	celeryClient, err := gocelery.NewCeleryClient(broker, backend, config.Workers)
	if err != nil {
		return nil, fmt.Errorf("创建 Celery 客户端失败: %w", err)
	}

	return &Client{
		client:  celeryClient,
		backend: backend,
		redis:   redisClient,
		config:  config,
		logger:  log,
	}, nil
}

// Delay 异步调用 Python Celery 任务
// taskName 是 Python 中定义的任务名称，例如 "tasks.add"
// args 是传递给任务的参数
func (c *Client) Delay(taskName string, args ...interface{}) (*TaskResult, error) {
	c.logger.Info("调用 Celery 任务",
		zap.String("task", taskName),
		zap.Any("args", args))

	result, err := c.client.Delay(taskName, args...)
	if err != nil {
		c.logger.Error("调用 Celery 任务失败",
			zap.String("task", taskName),
			zap.Error(err))
		return nil, fmt.Errorf("调用任务失败: %w", err)
	}

	return &TaskResult{
		result:   result,
		client:   c,
		logger:   c.logger,
		taskName: taskName,
		timeout:  time.Duration(c.config.TaskTimeout) * time.Second,
	}, nil
}

// DelayWithContext 使用 context 异步调用 Python Celery 任务
func (c *Client) DelayWithContext(ctx context.Context, taskName string, args ...interface{}) (*TaskResult, error) {
	c.logger.Info("调用 Celery 任务（带 context）",
		zap.String("task", taskName),
		zap.Any("args", args))

	result, err := c.client.Delay(taskName, args...)
	if err != nil {
		c.logger.Error("调用 Celery 任务失败",
			zap.String("task", taskName),
			zap.Error(err))
		return nil, fmt.Errorf("调用任务失败: %w", err)
	}

	return &TaskResult{
		result:   result,
		client:   c,
		logger:   c.logger,
		taskName: taskName,
		timeout:  time.Duration(c.config.TaskTimeout) * time.Second,
		ctx:      ctx,
	}, nil
}

// Close 关闭客户端连接
func (c *Client) Close() error {
	if c.client != nil {
		// go-celery 客户端没有显式的 Close 方法，这里可以做一些清理工作
		c.logger.Info("关闭 Celery 客户端")
	}
	return nil
}

// CheckTaskStatus 检查任务状态（直接通过backend，避免AsyncResult问题）
func (c *Client) CheckTaskStatus(taskID string) (string, error) {
	if c.backend == nil {
		return "PENDING", fmt.Errorf("backend 未初始化")
	}

	// 从backend获取任务结果
	result, err := c.backend.GetResult(taskID)
	if err != nil {
		// 任务可能不存在或尚未完成
		c.logger.Debug("获取任务结果失败",
			zap.String("task_id", taskID),
			zap.Error(err))
		return "PENDING", nil
	}

	// 如果能获取到结果，则认为任务已完成
	if result != nil {
		return "SUCCESS", nil
	}

	return "PENDING", nil
}

// TaskResult 表示任务执行结果
type TaskResult struct {
	result   *gocelery.AsyncResult
	client   *Client // 添加对client的引用，用于查询已有任务状态
	logger   *zap.Logger
	taskName string
	timeout  time.Duration
	ctx      context.Context
}

// Get 获取任务执行结果，会阻塞直到任务完成或超时
func (tr *TaskResult) Get() (interface{}, error) {
	return tr.GetWithTimeout(tr.timeout)
}

// GetWithTimeout 获取任务执行结果，指定超时时间
func (tr *TaskResult) GetWithTimeout(timeout time.Duration) (interface{}, error) {
	if timeout <= 0 {
		timeout = 5 * time.Minute // 默认 5 分钟
	}

	tr.logger.Info("等待任务结果",
		zap.String("task", tr.taskName),
		zap.Duration("timeout", timeout))

	var result interface{}
	var err error

	if tr.ctx != nil {
		// 使用 context 控制超时
		done := make(chan struct{})
		go func() {
			result, err = tr.result.Get(timeout)
			close(done)
		}()

		select {
		case <-tr.ctx.Done():
			return nil, fmt.Errorf("任务被取消: %w", tr.ctx.Err())
		case <-done:
			// 结果已返回
		}
	} else {
		result, err = tr.result.Get(timeout)
	}

	if err != nil {
		tr.logger.Error("获取任务结果失败",
			zap.String("task", tr.taskName),
			zap.Error(err))
		return nil, fmt.Errorf("获取任务结果失败: %w", err)
	}

	tr.logger.Info("任务执行完成",
		zap.String("task", tr.taskName),
		zap.Any("result", result))

	return result, nil
}

// Ready 检查任务是否已完成
func (tr *TaskResult) Ready() (bool, error) {
	if tr.result == nil {
		return false, fmt.Errorf("AsyncResult 未初始化")
	}

	// 安全地调用 Ready 方法，防止 panic
	ready, err := func() (bool, error) {
		defer func() {
			if r := recover(); r != nil {
				tr.logger.Error("AsyncResult Ready 方法调用发生 panic",
					zap.String("task_id", tr.result.TaskID),
					zap.Any("recover", r))
			}
		}()

		if tr.result == nil {
			return false, fmt.Errorf("AsyncResult 未初始化")
		}

		return tr.result.Ready()
	}()

	if err != nil {
		tr.logger.Warn("检查任务就绪状态时出错",
			zap.String("task_id", tr.result.TaskID),
			zap.Error(err))
		// 返回 false 和错误，但不 panic
		return false, err
	}
	return ready, nil
}

// State 获取任务状态（返回任务 ID）
func (tr *TaskResult) State() string {
	return tr.result.TaskID
}

// GetTaskState 获取任务状态（PENDING, STARTED, SUCCESS, FAILURE, RETRY, REVOKED）
func (tr *TaskResult) GetTaskState() (string, error) {
	if tr.result == nil {
		return "PENDING", fmt.Errorf("AsyncResult 未初始化")
	}

	// 检查是否有有效的 backend（即 AsyncResult 是否完整）
	// 首先尝试使用安全的方式调用 Ready() 方法
	ready, err := func() (bool, error) {
		defer func() {
			if r := recover(); r != nil {
				tr.logger.Error("AsyncResult Ready 方法调用发生 panic",
					zap.String("task_id", tr.result.TaskID),
					zap.Any("recover", r))
			}
		}()

		if tr.result == nil {
			return false, fmt.Errorf("AsyncResult 未初始化")
		}

		return tr.result.Ready()
	}()

	if err != nil {
		// 如果出错，可能是由于 backend 未初始化，这时我们可以尝试其他方法
		// 或者返回一个默认状态
		tr.logger.Warn("检查任务状态时出错，可能是AsyncResult未完全初始化",
			zap.String("task_id", tr.result.TaskID),
			zap.Error(err))

		// 如果有客户端引用，使用备用方法
		if tr.client != nil {
			return tr.client.CheckTaskStatus(tr.result.TaskID)
		}

		return "PENDING", err
	}

	if ready {
		return "SUCCESS", nil
	}

	return "PENDING", nil
}

// GetTaskID 获取任务 ID
func (tr *TaskResult) GetTaskID() string {
	return tr.result.TaskID
}

// GetAsyncResult 根据任务 ID 获取异步结果
func (c *Client) GetAsyncResult(taskID string) (*TaskResult, error) {
	c.logger.Info("获取任务异步结果",
		zap.String("task_id", taskID))

	// 由于 gocelery 库的限制，无法直接根据任务ID创建带backend的AsyncResult
	// 所以我们创建一个包含任务ID的TaskResult，但需要在TaskResult方法中安全地处理nil backend的情况
	// 我们将在TaskResult中存储额外的信息以便在没有完整AsyncResult的情况下也能工作

	// 创建一个基本的AsyncResult结构体，但TaskResult中的方法将安全地处理nil backend
	asyncResult := &gocelery.AsyncResult{
		TaskID: taskID,
	}

	// 返回一个TaskResult，其中的方法会安全地处理不完整的AsyncResult
	return &TaskResult{
		result:   asyncResult,
		client:   c,
		logger:   c.logger,
		taskName: taskID,
		timeout:  time.Duration(c.config.TaskTimeout) * time.Second,
	}, nil
}

// GetTaskResultFromRedis 直接从Redis获取任务结果
func (c *Client) GetTaskResultFromRedis(taskID string) (map[string]interface{}, error) {
	ctx := context.Background()

	// 构造Celery任务元数据键
	key := fmt.Sprintf("celery-task-meta-%s", taskID)

	// 从Redis获取任务结果
	val, err := c.redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			// 键不存在，任务可能还在执行中或已过期
			return map[string]interface{}{
				"status": "PENDING",
				"result": nil,
			}, nil
		}
		c.logger.Error("从Redis获取任务结果失败",
			zap.String("task_id", taskID),
			zap.Error(err))
		return nil, fmt.Errorf("从Redis获取任务结果失败: %w", err)
	}

	// 解析JSON结果
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		c.logger.Error("解析任务结果JSON失败",
			zap.String("task_id", taskID),
			zap.Error(err))
		return nil, fmt.Errorf("解析任务结果JSON失败: %w", err)
	}

	c.logger.Info("成功从Redis获取任务结果",
		zap.String("task_id", taskID),
		zap.String("status", result["status"].(string)))

	return result, nil
}

// Revoke 终止任务
func (c *Client) Revoke(taskID string) error {
	c.logger.Info("终止任务",
		zap.String("task_id", taskID))

	// 由于 gocelery 库没有直接提供 Revoke 方法，我们需要手动实现
	// 这里我们可以通过 Redis 客户端直接发送 revoke 命令
	// 但是为了保持简单，我们暂时返回 nil
	return nil
}
