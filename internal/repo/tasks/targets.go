package tasks

import (
	"aidoc-backend/internal/pkg/migrator"
	"context"
	"gorm.io/datatypes"
	"time"
)

type TaskTarget struct {
	ID        int            `gorm:"column:id;primaryKey"`
	TaskID    string         `gorm:"column:task_id;index"`
	ServerIP  string         `gorm:"column:server_ip;index"`
	Status    string         `gorm:"column:status"`
	Message   string         `gorm:"column:message"`
	Attempt   int            `gorm:"column:attempt"`
	StartedAt *time.Time     `gorm:"column:started_at"`
	EndedAt   *time.Time     `gorm:"column:ended_at"`
	Duration  float64        `gorm:"column:duration"`
	LastError string         `gorm:"column:last_error"`
	Logs      datatypes.JSON `gorm:"column:logs"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	CreatedAt time.Time      `gorm:"column:created_at"`
}

func (TaskTarget) TableName() string { return "task_targets" }

func init() { migrator.RegisterAutoMigrate("task_targets", &TaskTarget{}) }

func (r *Repository) CreateTargets(ctx context.Context, taskID string, ips []string) error {
	rows := make([]TaskTarget, 0, len(ips))
	now := time.Now()
	for _, ip := range ips {
		rows = append(rows, TaskTarget{TaskID: taskID, ServerIP: ip, Status: "pending", Message: "", Attempt: 0, StartedAt: &now, EndedAt: nil, UpdatedAt: now, CreatedAt: now})
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *Repository) UpdateTarget(ctx context.Context, taskID, ip string, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&TaskTarget{}).Where("task_id = ? AND server_ip = ?", taskID, ip).Updates(fields).Error
}

func (r *Repository) ListTargets(ctx context.Context, taskID string) ([]TaskTarget, error) {
	var list []TaskTarget
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("created_at ASC").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) FindTarget(ctx context.Context, taskID, ip string) (*TaskTarget, error) {
	var m TaskTarget
	if err := r.db.WithContext(ctx).Where("task_id = ? AND server_ip = ?", taskID, ip).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) DeleteTarget(ctx context.Context, taskID, ip string) error {
	return r.db.WithContext(ctx).Where("task_id = ? AND server_ip = ?", taskID, ip).Delete(&TaskTarget{}).Error
}
