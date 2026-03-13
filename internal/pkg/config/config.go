package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"aidoc-backend/internal/pkg/utils"

	"github.com/spf13/viper"
)

// Config 表示应用的整体配置。
type Config struct {
	App           AppConfig          `mapstructure:"app"`
	HTTP          HTTPConfig         `mapstructure:"http"`
	Log           LogConfig          `mapstructure:"log"`
	Database      DatabaseConfig     `mapstructure:"database"`
	VenusDatabase DatabaseConfig     `mapstructure:"venusDatabase"`
	Auth          AuthConfig         `mapstructure:"auth"`
	SSH           SSHConfig          `mapstructure:"ssh"`
	User          UserConfig         `mapstructure:"user"`
	Notifications NotificationConfig `mapstructure:"notifications"`
	Scheduler     SchedulerConfig    `mapstructure:"scheduler"`
	Harbor        HarborConfig       `mapstructure:"harbor"`
	Celery        CeleryConfig       `mapstructure:"celery"`
}

var (
	cfg  *Config
	once sync.Once
)

// Load 读取配置文件并允许环境变量覆盖。
func Load(path string) (*Config, error) {
	var err error
	once.Do(func() {
		if err = loadDotEnv(); err != nil {
			err = fmt.Errorf("加载 .env 失败: %w", err)
			return
		}

		v := viper.New()
		v.SetEnvPrefix("aidoc")
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
		v.AutomaticEnv()

		if path != "" {
			v.SetConfigFile(path)
			if readErr := v.ReadInConfig(); readErr != nil {
				err = fmt.Errorf("读取配置文件失败: %w", readErr)
				return
			}
		} else {
			configD := filepath.Join("configs", "config.d")
			envDir := filepath.Join("configs", "environments")
			localPath := filepath.Join("configs", "local.yaml")

			if utils.DirExists(configD) {
				if mergeErr := mergeDirYAML(v, configD); mergeErr != nil {
					err = mergeErr
					return
				}
			}

			env := v.GetString("app.env")
			if env == "" {
				env = os.Getenv("AIDOC_APP_ENV")
			}
			if env == "" {
				err = fmt.Errorf("缺少 app.env，用于选择 environments 配置")
				return
			}
			envFile := filepath.Join(envDir, env+".yaml")
			if !utils.FileExists(envFile) {
				err = fmt.Errorf("未找到环境配置文件: %s", envFile)
				return
			}
			if mergeErr := mergeFile(v, envFile); mergeErr != nil {
				err = mergeErr
				return
			}
			if utils.FileExists(localPath) {
				if mergeErr := mergeFile(v, localPath); mergeErr != nil {
					err = mergeErr
					return
				}
			}
		}

		var loaded Config
		if c, e := ReadApp(v); e != nil {
			err = e
			return
		} else {
			loaded.App = c
		}
		if c, e := ReadHTTP(v); e != nil {
			err = e
			return
		} else {
			loaded.HTTP = c
		}
		if c, e := ReadLog(v); e != nil {
			err = e
			return
		} else {
			loaded.Log = c
		}
		if c, e := ReadDatabase(v); e != nil {
			err = e
			return
		} else {
			loaded.Database = c
		}
		if c, e := ReadVenusDatabase(v); e != nil {
			err = e
			return
		} else {
			loaded.VenusDatabase = c
		}
		if c, e := ReadAuth(v); e != nil {
			err = e
			return
		} else {
			loaded.Auth = c
		}
		if c, e := ReadSSH(v); e != nil {
			err = e
			return
		} else {
			loaded.SSH = c
		}
		if c, e := ReadUser(v); e != nil {
			err = e
			return
		} else {
			loaded.User = c
		}

		if c, e := ReadNotifications(v); e != nil {
			err = e
			return
		} else {
			loaded.Notifications = c
		}

		if c, e := ReadScheduler(v); e != nil {
			err = e
			return
		} else {
			loaded.Scheduler = c
		}

		if c, e := ReadHarbor(v); e != nil {
			err = e
			return
		} else {
			loaded.Harbor = c
		}

		if c, e := ReadCelery(v); e != nil {
			err = e
			return
		} else {
			loaded.Celery = c
		}

		if validateErr := validate(&loaded); validateErr != nil {
			err = validateErr
			return
		}
		cfg = &loaded
	})

	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad 在配置加载失败时直接 panic，适用于主进程初始化。
func MustLoad(path string) *Config {
	conf, err := Load(path)
	if err != nil {
		panic(err)
	}
	return conf
}

// Addr 返回 HTTP 服务监听地址。
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.HTTP.Host, c.HTTP.Port)
}
