package tasks

import (
	"aidoc-backend/internal/pkg/migrator"
	"context"
	"time"
)

type TaskExecLog struct {
	ID        int       `gorm:"column:id;primaryKey"`
	TaskID    string    `gorm:"column:task_id;index"`
	ServerIP  string    `gorm:"column:server_ip;index"`
	Phase     string    `gorm:"column:phase;index"`
	Command   string    `gorm:"column:command"`
	Stdout    string    `gorm:"column:stdout"`
	Stderr    string    `gorm:"column:stderr"`
	Ok        bool      `gorm:"column:ok;index"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (TaskExecLog) TableName() string { return "task_exec_logs" }

func init() { migrator.RegisterAutoMigrate("task_exec_logs", &TaskExecLog{}) }

func (r *Repository) CreateLog(ctx context.Context, l *TaskExecLog) error {
	l.CreatedAt = time.Now()
	if !r.db.Migrator().HasTable(&TaskExecLog{}) {
		_ = r.db.WithContext(ctx).AutoMigrate(&TaskExecLog{})
	}
	return r.db.WithContext(ctx).Create(l).Error
}

func (r *Repository) CreateLogsBulk(ctx context.Context, entries []TaskExecLog) error {
	now := time.Now()
	for i := range entries {
		if entries[i].CreatedAt.IsZero() {
			entries[i].CreatedAt = now
		}
	}
	if !r.db.Migrator().HasTable(&TaskExecLog{}) {
		_ = r.db.WithContext(ctx).AutoMigrate(&TaskExecLog{})
	}
	return r.db.WithContext(ctx).Create(&entries).Error
}

func (r *Repository) ListLogsByTask(ctx context.Context, taskID string) ([]TaskExecLog, error) {
	var list []TaskExecLog
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("created_at ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) ListLogsByTaskAndIP(ctx context.Context, taskID, ip string) ([]TaskExecLog, error) {
	var list []TaskExecLog
	err := r.db.WithContext(ctx).Where("task_id = ? AND server_ip = ?", taskID, ip).Order("created_at ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
