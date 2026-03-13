package tasks

import (
	"context"
	"time"
)

type ListOptions struct {
	Type      string
	Name      string
	StartedBy string
	Status    string
	From      time.Time
	To        time.Time
	Page      int
	Size      int
}

func (r *Repository) ListWithFilters(ctx context.Context, opt ListOptions) ([]TaskModel, int64, error) {
	q := r.db.WithContext(ctx).Model(&TaskModel{})
	if opt.Type != "" {
		q = q.Where("type = ?", opt.Type)
	}
	if opt.Name != "" {
		q = q.Where("name LIKE ?", "%"+opt.Name+"%")
	}
	if opt.StartedBy != "" {
		q = q.Where("started_by = ?", opt.StartedBy)
	}
	if opt.Status != "" {
		q = q.Where("status = ?", opt.Status)
	}
	if !opt.From.IsZero() {
		q = q.Where("created_at >= ?", opt.From)
	}
	if !opt.To.IsZero() {
		q = q.Where("created_at <= ?", opt.To)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := opt.Page
	size := opt.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	offset := (page - 1) * size
	var list []TaskModel
	if err := q.Order("created_at DESC").Limit(size).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
