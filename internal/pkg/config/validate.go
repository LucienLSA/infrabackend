package config

import (
	"fmt"
	"strings"
)

func validate(c *Config) error {
	if c.HTTP.Host == "" {
		return fmt.Errorf("缺少 http.host")
	}
	if c.HTTP.Port <= 0 {
		return fmt.Errorf("缺少或非法 http.port")
	}
	if strings.ToLower(c.App.Env) == "prod" {
		if c.Auth.Secret == "" || c.Auth.Secret == "change-me" {
			return fmt.Errorf("生产环境必须设置有效的 auth.secret")
		}
		if c.Database.DSN == "" {
			return fmt.Errorf("生产环境必须设置有效的 database.dsn")
		}
	}
	return nil
}
