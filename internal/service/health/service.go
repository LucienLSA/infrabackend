package health

import (
	"context"

	dom "aidoc-backend/internal/domain/health"
	"aidoc-backend/internal/pkg/config"
)

// RootInfo 表示根路径公开的基础信息。
// 删除服务内 DTO，改用 domain 类型

// dbChecker 定义数据库探活所需的最小接口。
type dbChecker interface {
	Ping(ctx context.Context) error
}

// Service 负责聚合健康检查数据。
type Service struct {
	cfg *config.Config
	db  dbChecker
}

// NewService 创建健康检查服务。
func NewService(cfg *config.Config, db dbChecker) *Service {
	return &Service{
		cfg: cfg,
		db:  db,
	}
}

// Root 返回根路径展示的数据。
func (s *Service) Root() dom.RootInfo {
	return dom.RootInfo{
		Message: s.cfg.App.Name,
		Version: s.cfg.App.Version,
		Status:  "running",
	}
}

// Status 返回 /api/status 数据。
func (s *Service) Status(ctx context.Context) dom.Status {
	dbStatus := "disconnected"
	if s.db != nil {
		if err := s.db.Ping(ctx); err == nil {
			dbStatus = "connected"
		}
	}

	return dom.Status{
		Version:  s.cfg.App.Version,
		Status:   "running",
		Database: dbStatus,
	}
}
