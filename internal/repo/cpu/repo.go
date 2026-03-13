package cpu

import (
	"context"

	"gorm.io/gorm"
)

// Repository 负责服务器表操作。
type Repository struct {
	db *gorm.DB
}

// NewRepository 创建仓储。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ListCPU 返回全部CPU服务器。
func (r *Repository) ListCPU(ctx context.Context) ([]ServerModel, error) {
	var list []ServerModel
	if err := r.db.WithContext(ctx).Table("cpu_servers").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListGPU returns all GPU servers.
func (r *Repository) ListGPU(ctx context.Context) ([]ServerModel, error) {
	var list []ServerModel
	if err := r.db.WithContext(ctx).Table("gpu_servers").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// FindCPUByID 返回单个CPU服务器。
func (r *Repository) FindCPUByID(ctx context.Context, id int) (*ServerModel, error) {
	var model ServerModel
	if err := r.db.WithContext(ctx).Table("cpu_servers").First(&model, id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

// FindGPUByID 返回单个GPU服务器。
func (r *Repository) FindGPUByID(ctx context.Context, id int) (*ServerModel, error) {
	var model ServerModel
	if err := r.db.WithContext(ctx).Table("gpu_servers").First(&model, id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

// UpdateCPUFields 更新CPU服务器指定字段。
func (r *Repository) UpdateCPUFields(ctx context.Context, id int, fields map[string]any) error {
	return r.db.WithContext(ctx).Table("cpu_servers").Where("id = ?", id).Updates(fields).Error
}

// UpdateGPUFields 更新GPU服务器指定字段。
func (r *Repository) UpdateGPUFields(ctx context.Context, id int, fields map[string]any) error {
	return r.db.WithContext(ctx).Table("gpu_servers").Where("id = ?", id).Updates(fields).Error
}
