package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"aidoc-backend/internal/pkg/config"

	mysqlDriver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const pingTimeout = 5 * time.Second

// Client 封装 GORM 连接，提供统一的生命周期管理。
type Client struct {
	db *gorm.DB
}

// NewClient 按配置初始化数据库连接。
func NewClient(cfg config.DatabaseConfig) (*Client, error) {
	if cfg.DSN == "" {
		return nil, errors.New("未配置数据库 DSN")
	}

	gormCfg := &gorm.Config{
		Logger:                 gormlogger.Default.LogMode(gormlogger.Silent),
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	}
	if err := ensureDatabaseExists(cfg.DSN, gormCfg); err != nil {
		return nil, err
	}

	db, err := gorm.Open(gormmysql.Open(cfg.DSN), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层连接失败: %w", err)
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

// Ping 检测数据库连通性。
func (c *Client) Ping(ctx context.Context) error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	return sqlDB.PingContext(pingCtx)
}

// Close 关闭底层连接池。
func (c *Client) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// ensureDatabaseExists 连接前确认目标数据库存在，若无则创建。
func ensureDatabaseExists(dsn string, cfg *gorm.Config) error {
	parsed, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("解析数据库 DSN 失败: %w", err)
	}
	if parsed.DBName == "" {
		return nil
	}

	tmpCfg := *parsed
	tmpCfg.DBName = ""
	partialCfg := *cfg
	tmpDB, err := gorm.Open(gormmysql.Open(tmpCfg.FormatDSN()), &partialCfg)
	if err != nil {
		return fmt.Errorf("连接数据库实例失败: %w", err)
	}

	sqlDB, err := tmpDB.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()

	dbName := strings.ReplaceAll(parsed.DBName, "`", "``")
	stmt := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", dbName)
	if _, err := sqlDB.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("创建数据库失败: %w", err)
	}
	return nil
}
