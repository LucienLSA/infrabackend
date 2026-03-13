package connection

import (
	"context"
	"database/sql"

	"aidoc-backend/internal/domain/connection"

	"gorm.io/gorm"
)

// Repository 负责 connection_table 数据访问。
type Repository struct {
	db *gorm.DB
}

type statPair struct {
	Name  string `gorm:"column:name"`
	Total int64  `gorm:"column:total"`
}

type lengthSummary struct {
	AvgMeasured sql.NullFloat64 `gorm:"column:avg_measured"`
	MaxMeasured sql.NullFloat64 `gorm:"column:max_measured"`
	MinMeasured sql.NullFloat64 `gorm:"column:min_measured"`
	AvgMatched  sql.NullFloat64 `gorm:"column:avg_matched"`
	AvgDistance sql.NullFloat64 `gorm:"column:avg_distance"`
}

// NewRepository 创建仓储。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// SaveConnections 批量写入连接。
func (r *Repository) SaveConnections(ctx context.Context, connections []ConnectionInfoModel) error {
	if len(connections) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&connections).Error
}

// SavePorts 批量写入端口。
func (r *Repository) SavePorts(ctx context.Context, ports []PortInfoModel) error {
	if len(ports) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&ports).Error
}

// SaveCables 批量写入线缆。
func (r *Repository) SaveCables(ctx context.Context, cables []CableInfoModel) error {
	if len(cables) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&cables).Error
}

// SaveDevices 批量写入设备。
func (r *Repository) SaveDevices(ctx context.Context, devices []DeviceInfoModel) error {
	if len(devices) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&devices).Error
}

// ClearConnections 清空数据。
func (r *Repository) ClearConnections(ctx context.Context) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&ConnectionInfoModel{}).Error
}

// ListConnections 分页查询。
func (r *Repository) ListConnections(ctx context.Context, filter connection.ConnectionFilter) ([]ConnectionInfoModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&ConnectionInfoModel{})
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("`local_device` LIKE ? OR `remote_device` LIKE ? OR `local_port` LIKE ? OR `remote_port` LIKE ?", search, search, search, search)
	}
	if filter.Device != "" {
		query = query.Where("`local_device` = ? OR `remote_device` = ?", filter.Device, filter.Device)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Size > 0 {
		query = query.Offset((filter.Page - 1) * filter.Size).Limit(filter.Size)
	}
	var list []ConnectionInfoModel
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CountConnections 返回总数。
func (r *Repository) CountConnections(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&ConnectionInfoModel{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// CountDevices 返回设备总数。
func (r *Repository) CountDevices(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&DeviceInfoModel{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// CountPorts 返回端口总数。
func (r *Repository) CountPorts(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&PortInfoModel{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// CountCables 返回线缆总数。
func (r *Repository) CountCables(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&CableInfoModel{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// ListAllConnections 返回全部数据。
func (r *Repository) ListAllConnections(ctx context.Context) ([]ConnectionInfoModel, error) {
	var list []ConnectionInfoModel
	if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListDevices 返回设备列表。
func (r *Repository) ListDevices(ctx context.Context, filter connection.ConnectionFilter) ([]DeviceInfoModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&DeviceInfoModel{})
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("`device_name` LIKE ? OR `rack` LIKE ? OR `role` LIKE ?", search, search, search)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Size > 0 {
		query = query.Offset((filter.Page - 1) * filter.Size).Limit(filter.Size)
	}
	var list []DeviceInfoModel
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListPorts 返回端口列表。
func (r *Repository) ListPorts(ctx context.Context, filter connection.ConnectionFilter) ([]PortInfoModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&PortInfoModel{})
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("`device_name` LIKE ? OR `port_name` LIKE ?", search, search)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Size > 0 {
		query = query.Offset((filter.Page - 1) * filter.Size).Limit(filter.Size)
	}
	var list []PortInfoModel
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListCables 返回线缆列表。
func (r *Repository) ListCables(ctx context.Context, filter connection.ConnectionFilter) ([]CableInfoModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&CableInfoModel{})
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("`cable_id` LIKE ? OR `local_device` LIKE ? OR `remote_device` LIKE ?", search, search, search)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Size > 0 {
		query = query.Offset((filter.Page - 1) * filter.Size).Limit(filter.Size)
	}
	var list []CableInfoModel
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GroupConnectionTypes 返回连接类型分布。
func (r *Repository) GroupConnectionTypes(ctx context.Context) ([]statPair, error) {
	var rows []statPair
	err := r.db.WithContext(ctx).
		Model(&ConnectionInfoModel{}).
		Select("`connection_type` AS name, COUNT(*) AS total").
		Group("`connection_type`").
		Scan(&rows).Error
	return rows, err
}

// GroupDeviceRoles 返回设备角色分布。
func (r *Repository) GroupDeviceRoles(ctx context.Context) ([]statPair, error) {
	var rows []statPair
	err := r.db.WithContext(ctx).
		Model(&DeviceInfoModel{}).
		Select("`role` AS name, COUNT(*) AS total").
		Group("`role`").
		Scan(&rows).Error
	return rows, err
}

// GroupCabinets 返回机柜分布。
func (r *Repository) GroupCabinets(ctx context.Context) ([]statPair, error) {
	var rows []statPair
	err := r.db.WithContext(ctx).
		Model(&ConnectionInfoModel{}).
		Select("`rack` AS name, COUNT(*) AS total").
		Group("`rack`").
		Scan(&rows).Error
	return rows, err
}

// GroupPortStatus 返回端口状态分布。
func (r *Repository) GroupPortStatus(ctx context.Context) ([]statPair, error) {
	var rows []statPair
	err := r.db.WithContext(ctx).
		Model(&PortInfoModel{}).
		Select("`status` AS name, COUNT(*) AS total").
		Group("`status`").
		Scan(&rows).Error
	return rows, err
}

// LengthStats 返回长度统计。
func (r *Repository) LengthStats(ctx context.Context) (lengthSummary, error) {
	var summary lengthSummary
	err := r.db.WithContext(ctx).
		Model(&ConnectionInfoModel{}).
		Select("AVG(`measured_length`) AS avg_measured, MAX(`measured_length`) AS max_measured, MIN(`measured_length`) AS min_measured, AVG(`matched_length`) AS avg_matched, AVG(`distance`) AS avg_distance").
		Scan(&summary).Error
	return summary, err
}
