package softwarerepo

import (
	"aidoc-backend/internal/pkg/migrator"
	"embed"
)

//go:embed migrations/*.sql
var sqlFS embed.FS

func init() {
	migrator.RegisterSQLSet("software_repo", sqlFS, "migrations")
}
