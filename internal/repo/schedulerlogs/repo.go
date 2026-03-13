package schedulerlogs

import (
    "context"
    "strings"

    "gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

type Filters struct {
    Type     string
    ServerID int
    Status   string
}

func (r *Repository) List(ctx context.Context, f Filters, page, size int, sortBy, order string) ([]SchedulerEventModel, int64, error) {
    if page <= 0 {
        page = 1
    }
    if size <= 0 {
        size = 200
    }
    q := r.db.WithContext(ctx).Model(&SchedulerEventModel{})
    if s := strings.TrimSpace(f.Type); s != "" {
        q = q.Where("type = ?", s)
    }
    if f.ServerID > 0 {
        q = q.Where("server_id = ?", f.ServerID)
    }
    if s := strings.TrimSpace(f.Status); s != "" {
        q = q.Where("status = ?", s)
    }
    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, err
    }
    col := "time"
    switch strings.TrimSpace(strings.ToLower(sortBy)) {
    case "type":
        col = "type"
    case "server_id":
        col = "server_id"
    case "status":
        col = "status"
    case "time":
        col = "time"
    }
    ord := "desc"
    if strings.ToLower(strings.TrimSpace(order)) == "asc" {
        ord = "asc"
    }
    offset := (page - 1) * size
    q = q.Order(col + " " + ord).Limit(size).Offset(offset)
    var rows []SchedulerEventModel
    if err := q.Find(&rows).Error; err != nil {
        return nil, 0, err
    }
    return rows, total, nil
}

func (r *Repository) Create(ctx context.Context, m *SchedulerEventModel) error {
    return r.db.WithContext(ctx).Create(m).Error
}

