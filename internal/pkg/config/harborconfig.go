package config

import (
	"time"

	"github.com/spf13/viper"
)

// HarborConfig 表示 Harbor 镜像仓库的配置。
type HarborConfig struct {
	// Harbor API 地址
	APIURL string `mapstructure:"api_url"`
	// Harbor 登录用户名
	Username string `mapstructure:"username"`
	// Harbor 登录密码
	Password string `mapstructure:"password"`
	// 连接超时时间（秒）
	Timeout time.Duration `mapstructure:"timeout"`
}

// ReadHarbor 从配置中读取 Harbor 配置。
func ReadHarbor(v *viper.Viper) (HarborConfig, error) {
	var cfg HarborConfig

	// 设置默认值
	v.SetDefault("harbor.api_url", "http://localhost:8080/api/v2.0")
	v.SetDefault("harbor.username", "admin")
	v.SetDefault("harbor.password", "Harbor12345")
	v.SetDefault("harbor.timeout", 10)

	if err := v.UnmarshalKey("harbor", &cfg); err != nil {
		return HarborConfig{}, err
	}

	// 转换超时时间为 time.Duration
	if cfg.Timeout > 0 {
		cfg.Timeout = cfg.Timeout * time.Second
	} else {
		cfg.Timeout = 10 * time.Second
	}

	return cfg, nil
}
