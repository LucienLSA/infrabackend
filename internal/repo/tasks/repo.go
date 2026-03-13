package tasks

import (
	"context"
	"gorm.io/gorm"
	"time"
)

// Repository 负责任务表的数据访问。
type Repository struct{ db *gorm.DB }

// NewRepository 创建任务仓储实例。
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// Create 新增任务记录。
func (r *Repository) Create(ctx context.Context, m *TaskModel) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// UpdateFields 按 task_id 更新指定字段。
func (r *Repository) UpdateFields(ctx context.Context, taskID string, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&TaskModel{}).Where("task_id = ?", taskID).Updates(fields).Error
}

// FindByTaskID 按 task_id 查询任务记录。
func (r *Repository) FindByTaskID(ctx context.Context, taskID string) (*TaskModel, error) {
	var m TaskModel
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) ListSince(ctx context.Context, since time.Time) ([]TaskModel, error) {
	var list []TaskModel
	if err := r.db.WithContext(ctx).Where("created_at >= ?", since).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) ListUpdatedSince(ctx context.Context, since time.Time) ([]TaskModel, error) {
	var list []TaskModel
	if err := r.db.WithContext(ctx).Where("updated_at >= ?", since).Order("updated_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) ListCompletedSince(ctx context.Context, since time.Time) ([]TaskModel, error) {
	var list []TaskModel
	if err := r.db.WithContext(ctx).Where("completed_at >= ?", since).Order("completed_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) DeleteByTaskID(ctx context.Context, taskID string) error {
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&TaskModel{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) DeleteTargetsByTaskID(ctx context.Context, taskID string) error {
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&TaskTarget{}).Error; err != nil {
		return err
	}
	return nil
}
