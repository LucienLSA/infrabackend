package celery

import (
	"aidoc-backend/internal/pkg/config"
)

// NewClientFromConfig 从配置创建 Celery 客户端
func NewClientFromConfig(cfg config.CeleryConfig) (*Client, error) {
	return NewClient(CeleryClientConfig{
		BrokerURL:            cfg.BrokerURL,
		BackendURL:           cfg.BackendURL,
		Workers:              cfg.Workers,
		TaskTimeout:          cfg.TaskTimeout,
		ResultBackendEnabled: cfg.ResultBackendEnabled,
	})
}
