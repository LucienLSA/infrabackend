package venus

import (
	"context"
	"errors"
	"fmt"

	"aidoc-backend/internal/pkg/venusdb"

	"gorm.io/gorm"
)

// RawRepository 提供对 venus_master 任意表的简单读取能力。
type RawRepository struct {
	db *gorm.DB
}

// NewRawRepository 创建原始仓储。
func NewRawRepository(client *venusdb.Client) *RawRepository {
	if client == nil {
		return nil
	}
	return &RawRepository{db: client.DB()}
}

// FetchAll 返回指定表的前 limit 行（limit<=0 时返回全部）。
func (r *RawRepository) FetchAll(ctx context.Context, table string, limit int) ([]map[string]any, error) {
	if r == nil {
		return nil, errors.New("raw repository not initialized")
	}
	if table == "" {
		return nil, errors.New("table name required")
	}

	query := r.db.WithContext(ctx).Table(table)
	if limit > 0 {
		query = query.Limit(limit)
	}

	var rows []map[string]any
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("query table %s failed: %w", table, err)
	}
	return rows, nil
}
