package venusdb

import (
	"errors"
	"fmt"

	"aidoc-backend/internal/pkg/config"

	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// ErrMissingDSN 未配置 venus_master 数据源。
var ErrMissingDSN = errors.New("未配置 venusDatabase.dsn")

// Client 封装 venus_master 的 GORM 连接。
type Client struct {
	db *gorm.DB
}

// NewClient 按配置创建只读客户端（不尝试创建数据库）。
func NewClient(cfg config.DatabaseConfig) (*Client, error) {
	if cfg.DSN == "" {
		return nil, ErrMissingDSN
	}

	gormCfg := &gorm.Config{
		Logger:                 gormlogger.Default.LogMode(gormlogger.Silent),
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	}

	db, err := gorm.Open(gormmysql.Open(cfg.DSN), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("连接 venusMaster 失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取 venusMaster 底层连接失败: %w", err)
	}

	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}

	return &Client{db: db}, nil
}

// DB 返回底层 GORM 句柄。
func (c *Client) DB() *gorm.DB {
	return c.db
}

// Close 关闭连接池。
func (c *Client) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
