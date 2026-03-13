package tasks

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

type TaskModel struct {
	ID          int        `gorm:"column:id;primaryKey"`                         // 主键ID
	TaskID      string     `gorm:"column:task_id;type:varchar(191);uniqueIndex"` // 任务ID
	Type        string     `gorm:"column:type"`                                  // 任务类型
	Name        string     `gorm:"column:name"`                                  // 任务名称
	StartedBy   string     `gorm:"column:started_by"`                            // 发起用户
	Status      string     `gorm:"column:status"`                                // 任务状态
	Payload     string     `gorm:"column:payload"`                               // 任务负载
	Result      string     `gorm:"column:result"`                                // 任务结果
	LogsPath    string     `gorm:"column:logs_path"`                             // 任务日志路径
	CreatedAt   time.Time  `gorm:"column:created_at"`                            // 创建时间
	StartedAt   time.Time  `gorm:"column:started_at"`                            // 开始时间
	UpdatedAt   time.Time  `gorm:"column:updated_at"`                            // 更新时间
	CompletedAt *time.Time `gorm:"column:completed_at"`                          // 完成时间（可空）
}

func (TaskModel) TableName() string { return "tasks" }

func init() {
	migrator.RegisterAutoMigrate("tasks", &TaskModel{})
}
