package softwarerepo

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

type PackageModel struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`                                     // 主键ID
	Name        string    `gorm:"column:name;size:191;not null;index:idx_pkg_name_normal" json:"name"`              // 软件包名称
	Version     string    `gorm:"column:version;size:64;not null;index" json:"version"`                             // 软件包版本
	Arch        string    `gorm:"column:arch;size:32;not null;index:idx_pkg_arch_os,priority:1" json:"arch"`        // 架构
	OS          string    `gorm:"column:os;size:64;not null;index:idx_pkg_arch_os,priority:2" json:"os"`            // 操作系统
	SizeBytes   uint64    `gorm:"column:size_bytes;not null;index" json:"size_bytes"`                               // 软件包大小（字节）
	RepoAbsPath string    `gorm:"column:repo_abs_path;type:varchar(191);not null;uniqueIndex" json:"repo_abs_path"` // 软件包在仓库中的绝对路径
	CreatedAt   time.Time `gorm:"column:created_at;precision:3" json:"created_at"`                                  // 创建时间
	UpdatedAt   time.Time `gorm:"column:updated_at;precision:3" json:"updated_at"`                                  // 更新时间
}

func (PackageModel) TableName() string { return "software_packages" }

func init() {
	migrator.RegisterAutoMigrate("software_packages", &PackageModel{})
}
