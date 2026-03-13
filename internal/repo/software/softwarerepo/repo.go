package softwarerepo

import (
	"context"

	"gorm.io/gorm"
)

// Repository 负责软件包仓库的数据访问。
type Repository struct{ db *gorm.DB }

// NewRepository 创建软件仓储实例。
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

type ListFilter struct {
	NameLike string
	Version  string
	Arch     string
	OS       string
}

func (r *Repository) List(ctx context.Context, f ListFilter, page, pageSize int, sortBy, order string) ([]PackageModel, int64, error) {
	var items []PackageModel
	var total int64
	q := r.db.WithContext(ctx).Model(&PackageModel{})
	if f.NameLike != "" {
		q = q.Where("name LIKE ?", "%"+f.NameLike+"%")
	}
	if f.Version != "" {
		q = q.Where("version = ?", f.Version)
	}
	if f.Arch != "" {
		q = q.Where("arch = ?", f.Arch)
	}
	if f.OS != "" {
		q = q.Where("os = ?", f.OS)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page <= 0 {
		page = 1
	}
	offset := 0
	if pageSize > 0 {
		offset = (page - 1) * pageSize
	}
	sb := map[string]string{
		"name":       "name",
		"version":    "version",
		"size_bytes": "size_bytes",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}
	col, ok := sb[sortBy]
	if !ok || col == "" {
		col = "created_at"
	}
	ord := "desc"
	if order == "asc" {
		ord = "asc"
	}
	if pageSize > 0 {
		if err := q.Order(col + " " + ord).Limit(pageSize).Offset(offset).Find(&items).Error; err != nil {
			return nil, 0, err
		}
	} else {
		if err := q.Order(col + " " + ord).Find(&items).Error; err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (r *Repository) FindByID(ctx context.Context, id uint64) (*PackageModel, error) {
	var m PackageModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) FindUnique(ctx context.Context, name, version, arch, os string) (*PackageModel, error) {
	var m PackageModel
	err := r.db.WithContext(ctx).Where("name = ? AND version = ? AND arch = ? AND os = ?", name, version, arch, os).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) Create(ctx context.Context, m *PackageModel) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *Repository) UpdateFields(ctx context.Context, id uint64, fields map[string]any) (*PackageModel, error) {
	var m PackageModel
	tx := r.db.WithContext(ctx).Model(&PackageModel{}).Where("id = ?", id).Updates(fields)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) DeleteByID(ctx context.Context, id uint64) (*PackageModel, error) {
	m, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Delete(&PackageModel{}, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return m, nil
}
