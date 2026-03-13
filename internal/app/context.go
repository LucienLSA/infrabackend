package app

import (
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	"aidoc-backend/internal/pkg/venusdb"
	authsvc "aidoc-backend/internal/service/auth"
	"go.uber.org/zap"
)

// Context 聚合应用运行期依赖（配置/数据库/日志/认证）。
type Context struct {
	Config  *config.Config
	DB      *database.Client
	VenusDB *venusdb.Client
	Log     *zap.Logger
	Auth    *authsvc.Service
}
