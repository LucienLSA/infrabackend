package logger

import (
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	global *zap.Logger
	once   sync.Once
	envDev bool
)

// Init 初始化全局日志实例，并根据环境选择编码器（prod: json；其他: console）。
func Init(level string, env string) (*zap.Logger, error) {
	var initErr error
	once.Do(func() {
		var cfg zap.Config
		if strings.ToLower(env) == "prod" {
			cfg = zap.NewProductionConfig()
			cfg.Encoding = "json"
			cfg.EncoderConfig.TimeKey = "time"
			cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		} else {
			cfg = zap.NewDevelopmentConfig()
			cfg.Encoding = "console"
			cfg.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339Nano)
		}
		cfg.Level = zap.NewAtomicLevelAt(parseLevel(level))
		logger, err := cfg.Build()
		if err != nil {
			initErr = err
			return
		}
		global = logger
		envDev = strings.ToLower(env) != "prod"
	})

	if initErr != nil {
		return nil, initErr
	}
	return global, nil
}

// L 返回全局日志实例，未初始化时返回空指针以便调用方自行处理。
func L() *zap.Logger {
	return global
}

func IsDev() bool {
	return envDev
}

func parseLevel(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}
