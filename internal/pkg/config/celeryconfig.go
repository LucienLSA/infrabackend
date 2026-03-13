package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// CeleryConfig 表示 Celery 客户端配置
type CeleryConfig struct {
	// Broker URL，例如: redis://localhost:6379/0 或 amqp://guest:guest@localhost:5672/
	BrokerURL string `mapstructure:"broker_url"`
	// Backend URL，用于存储任务结果，例如: redis://localhost:6379/0
	BackendURL string `mapstructure:"backend_url"`
	// 工作协程数量
	Workers int `mapstructure:"workers"`
	// 任务超时时间（秒），0 表示不超时
	TaskTimeout int `mapstructure:"task_timeout"`
	// 是否启用结果后端
	ResultBackendEnabled bool `mapstructure:"result_backend_enabled"`
}

// DefaultCeleryConfig 返回默认的 Celery 配置
func DefaultCeleryConfig() CeleryConfig {
	return CeleryConfig{
		BrokerURL:            "redis://localhost:6379/0",
		BackendURL:           "redis://localhost:6379/0",
		Workers:              1,
		TaskTimeout:          300, // 5 分钟
		ResultBackendEnabled: true,
	}
}

// ReadCelery 从 viper 读取 Celery 配置
func ReadCelery(v *viper.Viper) (CeleryConfig, error) {
	cfg := DefaultCeleryConfig()
	if err := v.UnmarshalKey("celery", &cfg); err != nil {
		return cfg, fmt.Errorf("读取 celery 配置失败: %w", err)
	}
	return cfg, nil
}
