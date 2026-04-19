package envcheck

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Repository 负责 env-check 相关查询。
type Repository struct {
	db *gorm.DB
}

// NewRepository 创建仓储。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ListServers 支持基本过滤与分页。
func (r *Repository) ListServers(ctx context.Context, filters Filters) ([]ServerModel, int64, error) {
	// 构建联合查询 SQL
	unionSQL := `
		(
			SELECT id, name, ip_address, 'gpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, gpu_count, gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password FROM gpu_servers
			UNION ALL
			SELECT id, name, ip_address, 'cpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password FROM cpu_servers
			UNION ALL
			SELECT id, name, ip_address, 'storage-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password FROM storage_servers
		) as servers
	`

	// 从联合查询结果中查询
	query := r.db.WithContext(ctx).Table(unionSQL)

	if filters.Search != "" {
		search := "%" + filters.Search + "%"
		query = query.Where("name LIKE ? OR ip_address LIKE ? OR location LIKE ?", search, search, search)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.ServerType != "" {
		query = query.Where("server_type = ?", filters.ServerType)
	}
	if filters.Location != "" {
		query = query.Where("location LIKE ?", "%"+filters.Location+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filters.PageSize > 0 {
		offset := (filters.Page - 1) * filters.PageSize
		query = query.Offset(offset).Limit(filters.PageSize)
	}

	var list []ServerModel
	if err := query.Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// FindServerByID 返回单个服务器。
func (r *Repository) FindServerByID(ctx context.Context, id int) (*ServerModel, error) {
	// 先从 GPU 服务器表查询
	var gpuServer ServerModel
	gpuQuery := r.db.WithContext(ctx).Table("gpu_servers").Select("id, name, ip_address, 'gpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, gpu_count, gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := gpuQuery.First(&gpuServer).Error; err == nil {
		return &gpuServer, nil
	}

	// 再从 CPU 服务器表查询
	var cpuServer ServerModel
	cpuQuery := r.db.WithContext(ctx).Table("cpu_servers").Select("id, name, ip_address, 'cpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := cpuQuery.First(&cpuServer).Error; err == nil {
		return &cpuServer, nil
	}

	// 最后从存储服务器表查询
	var storageServer ServerModel
	storageQuery := r.db.WithContext(ctx).Table("storage_servers").Select("id, name, ip_address, 'storage-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := storageQuery.First(&storageServer).Error; err == nil {
		return &storageServer, nil
	}

	return nil, gorm.ErrRecordNotFound
}

// UpdateServerFields 更新服务器字段。
func (r *Repository) UpdateServerFields(ctx context.Context, id int, values map[string]any) error {
	return r.db.WithContext(ctx).Model(&ServerModel{}).Where("id = ?", id).Updates(values).Error
}

// CreateRecord 新增检查记录。
func (r *Repository) CreateRecord(ctx context.Context, record *EnvCheckRecordModel) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// UpdateRecordFields 更新检查记录。
func (r *Repository) UpdateRecordFields(ctx context.Context, id int, values map[string]any) error {
	return r.db.WithContext(ctx).Model(&EnvCheckRecordModel{}).Where("id = ?", id).Updates(values).Error
}

// CreateGPUResult 新增 GPU 检查结果。
func (r *Repository) CreateGPUResult(ctx context.Context, result *GPUCheckResultModel) error {
	return r.db.WithContext(ctx).Create(result).Error
}

// RecentRecords 统计最近记录。
func (r *Repository) RecentRecords(ctx context.Context, since time.Time) ([]EnvCheckRecordModel, error) {
	var list []EnvCheckRecordModel
	if err := r.db.WithContext(ctx).
		Where("started_at >= ?", since).
		Select("id, server_id, overall_result").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// LatestGPUResult 返回指定服务器的最新 GPU 检查结果。
func (r *Repository) LatestGPUResult(ctx context.Context, serverID int) (*GPUCheckResultModel, error) {
	var result GPUCheckResultModel
	if err := r.db.WithContext(ctx).
		Where("server_id = ?", serverID).
		Order("start_time DESC, id DESC").
		Limit(1).
		First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

// ListDeviceInfo 返回所有设备信息。
func (r *Repository) ListDeviceInfo(ctx context.Context) ([]DeviceInfoModel, error) {
	var list []DeviceInfoModel
	if err := r.db.WithContext(ctx).
		Model(&DeviceInfoModel{}).
		Order("id ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// FindDeviceInfo 返回匹配的设备信息。
func (r *Repository) FindDeviceInfo(ctx context.Context, host, ip string) (*DeviceInfoModel, error) {
	var model DeviceInfoModel
	query := r.db.WithContext(ctx).Model(&DeviceInfoModel{})
	if strings.TrimSpace(host) != "" {
		if err := query.Where("hostname = ?", host).First(&model).Error; err == nil {
			return &model, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if strings.TrimSpace(ip) != "" {
		if err := query.Where("bmc_ip = ?", ip).First(&model).Error; err == nil {
			return &model, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	return nil, gorm.ErrRecordNotFound
}

// CreateDeviceInfo 插入新纪录。
func (r *Repository) CreateDeviceInfo(ctx context.Context, model *DeviceInfoModel) error {
	return r.db.WithContext(ctx).Create(model).Error
}

// FindEnvServer 返回单个环境服务器。
func (r *Repository) FindEnvServer(ctx context.Context, id int) (*ServerModel, error) {
	// 先从 GPU 服务器表查询
	var gpuServer ServerModel
	gpuQuery := r.db.WithContext(ctx).Table("gpu_servers").Select("id, name, ip_address, 'gpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, gpu_count, gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := gpuQuery.First(&gpuServer).Error; err == nil {
		return &gpuServer, nil
	}

	// 再从 CPU 服务器表查询
	var cpuServer ServerModel
	cpuQuery := r.db.WithContext(ctx).Table("cpu_servers").Select("id, name, ip_address, 'cpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := cpuQuery.First(&cpuServer).Error; err == nil {
		return &cpuServer, nil
	}

	// 最后从存储服务器表查询
	var storageServer ServerModel
	storageQuery := r.db.WithContext(ctx).Table("storage_servers").Select("id, name, ip_address, 'storage-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id = ?", id)
	if err := storageQuery.First(&storageServer).Error; err == nil {
		return &storageServer, nil
	}

	return nil, gorm.ErrRecordNotFound
}

// ListServerIDs 返回所有服务器 ID。
func (r *Repository) ListServerIDs(ctx context.Context) ([]int, error) {
	var ids []int
	if err := r.db.WithContext(ctx).Model(&ServerModel{}).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// FindServerByIP 根据 IP 查询服务器。
func (r *Repository) FindServerByIP(ctx context.Context, ip string) (*ServerModel, error) {
	// 先从 GPU 服务器表查询
	var gpuServer ServerModel
	gpuQuery := r.db.WithContext(ctx).Table("gpu_servers").Select("id, name, ip_address, 'gpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, gpu_count, gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("ip_address = ?", ip)
	if err := gpuQuery.First(&gpuServer).Error; err == nil {
		return &gpuServer, nil
	}

	// 再从 CPU 服务器表查询
	var cpuServer ServerModel
	cpuQuery := r.db.WithContext(ctx).Table("cpu_servers").Select("id, name, ip_address, 'cpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("ip_address = ?", ip)
	if err := cpuQuery.First(&cpuServer).Error; err == nil {
		return &cpuServer, nil
	}

	// 最后从存储服务器表查询
	var storageServer ServerModel
	storageQuery := r.db.WithContext(ctx).Table("storage_servers").Select("id, name, ip_address, 'storage-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("ip_address = ?", ip)
	if err := storageQuery.First(&storageServer).Error; err == nil {
		return &storageServer, nil
	}

	return nil, gorm.ErrRecordNotFound
}

// CreateServer 新增服务器。
func (r *Repository) CreateServer(ctx context.Context, server *ServerModel) error {
	return r.db.WithContext(ctx).Create(server).Error
}

// LatestRecord 返回最新记录。
func (r *Repository) LatestRecord(ctx context.Context, serverID int) (*EnvCheckRecordModel, error) {
	var record EnvCheckRecordModel
	if err := r.db.WithContext(ctx).
		Preload("Server").
		Where("server_id = ?", serverID).
		Order("started_at DESC").
		First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// ListRecordsByServer 返回指定服务器的记录。
func (r *Repository) ListRecordsByServer(ctx context.Context, serverID int, limit int) ([]EnvCheckRecordModel, error) {
	query := r.db.WithContext(ctx).Model(&EnvCheckRecordModel{}).
		Preload("Server").
		Where("server_id = ?", serverID).
		Order("started_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	var list []EnvCheckRecordModel
	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListServersByIDs 返回服务器列表。
func (r *Repository) ListServersByIDs(ctx context.Context, ids []int) ([]ServerModel, error) {
	if len(ids) == 0 {
		return []ServerModel{}, nil
	}

	// 从 GPU 服务器表查询
	var gpuServers []ServerModel
	gpuQuery := r.db.WithContext(ctx).Table("gpu_servers").Select("id, name, ip_address, 'gpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, gpu_count, gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id IN ?", ids)
	if err := gpuQuery.Find(&gpuServers).Error; err != nil {
		return nil, err
	}

	// 从 CPU 服务器表查询
	var cpuServers []ServerModel
	cpuQuery := r.db.WithContext(ctx).Table("cpu_servers").Select("id, name, ip_address, 'cpu-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id IN ?", ids)
	if err := cpuQuery.Find(&cpuServers).Error; err != nil {
		return nil, err
	}

	// 从存储服务器表查询
	var storageServers []ServerModel
	storageQuery := r.db.WithContext(ctx).Table("storage_servers").Select("id, name, ip_address, 'storage-server' as server_type, location, status, cpu_model, cpu_cores, CAST(REPLACE(memory, 'GB', '') AS UNSIGNED) as total_memory, disk_count, 0 as gpu_count, '' as gpu_model, '' as gpu_memory, '' as gpu_driver, os as os_name, '' as os_version, kernel as kernel_version, last_update as last_check_at, ssh_port, ssh_username, ssh_password").Where("id IN ?", ids)
	if err := storageQuery.Find(&storageServers).Error; err != nil {
		return nil, err
	}

	// 合并服务器列表
	servers := append(gpuServers, cpuServers...)
	servers = append(servers, storageServers...)
	return servers, nil
}

// FindConfig 根据 ID 返回配置。
func (r *Repository) FindConfig(ctx context.Context, id int) (*CheckConfigModel, error) {
	var cfg CheckConfigModel
	if err := r.db.WithContext(ctx).First(&cfg, id).Error; err != nil {
		return nil, err
	}
	return &cfg, nil
}

// ListHistory 分页返回历史记录。
func (r *Repository) ListHistory(ctx context.Context, filters HistoryFilters) ([]EnvCheckRecordModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&EnvCheckRecordModel{}).Preload("Server")
	if filters.ServerID > 0 {
		query = query.Where("server_id = ?", filters.ServerID)
	}
	if !filters.StartDate.IsZero() {
		query = query.Where("started_at >= ?", filters.StartDate)
	}
	if !filters.EndDate.IsZero() {
		query = query.Where("started_at <= ?", filters.EndDate)
	}
	query = query.Order("started_at DESC")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filters.PageSize > 0 {
		offset := (filters.Page - 1) * filters.PageSize
		query = query.Offset(offset).Limit(filters.PageSize)
	}
	var list []EnvCheckRecordModel
	if err := query.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// HistoryFilters 控制历史查询。
type HistoryFilters struct {
	Page      int
	PageSize  int
	ServerID  int
	StartDate time.Time
	EndDate   time.Time
}

// ListConfigs 返回检查配置。
func (r *Repository) ListConfigs(ctx context.Context, serverType string, isActive *bool) ([]CheckConfigModel, error) {
	query := r.db.WithContext(ctx).Model(&CheckConfigModel{})
	if serverType != "" {
		query = query.Where("server_type = ?", serverType)
	}
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}
	var configs []CheckConfigModel
	if err := query.Order("updated_at DESC").Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

// UpsertConfig 创建或更新配置（若 ID 为 0 则按 server_type+name 查重）。
func (r *Repository) UpsertConfig(ctx context.Context, cfg CheckConfigModel) (CheckConfigModel, error) {
	if cfg.ID == 0 {
		var existing CheckConfigModel
		err := r.db.WithContext(ctx).
			Where("server_type = ? AND config_name = ?", cfg.ServerType, cfg.ConfigName).
			First(&existing).Error
		if err == nil {
			cfg.ID = existing.ID
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return CheckConfigModel{}, err
		}
	}

	if cfg.ID == 0 {
		if err := r.db.WithContext(ctx).Create(&cfg).Error; err != nil {
			return CheckConfigModel{}, err
		}
		return cfg, nil
	}

	if err := r.db.WithContext(ctx).Model(&CheckConfigModel{}).Where("id = ?", cfg.ID).
		Updates(map[string]any{
			"config_name": cfg.ConfigName,
			"server_type": cfg.ServerType,
			"description": cfg.Description,
			"check_items": cfg.CheckItems,
			"is_active":   cfg.IsActive,
		}).Error; err != nil {
		return CheckConfigModel{}, err
	}
	var updated CheckConfigModel
	if err := r.db.WithContext(ctx).First(&updated, cfg.ID).Error; err != nil {
		return CheckConfigModel{}, err
	}
	return updated, nil
}

// DeleteConfig 删除配置。
func (r *Repository) DeleteConfig(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Model(&CheckConfigModel{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"is_active":  false,
			"updated_at": time.Now(),
		}).Error
}

// ConfigSummary 返回配置统计。
func (r *Repository) ConfigSummary(ctx context.Context) ([]ConfigSummaryRow, error) {
	var rows []ConfigSummaryRow
	err := r.db.WithContext(ctx).Model(&CheckConfigModel{}).
		Select("server_type, COUNT(*) AS total, SUM(CASE WHEN is_active THEN 1 ELSE 0 END) AS active").
		Group("server_type").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// Filters 表示查询过滤条件。
type Filters struct {
	Page       int
	PageSize   int
	Search     string
	Status     string
	ServerType string
	Location   string
}

// Normalize 填充默认值。
func (f *Filters) Normalize() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize < 0 || f.PageSize > 100 {
		f.PageSize = 10
	}
	f.Status = strings.TrimSpace(f.Status)
	f.ServerType = strings.TrimSpace(f.ServerType)
	f.Location = strings.TrimSpace(f.Location)
	f.Search = strings.TrimSpace(f.Search)
}

// CreateTask 新建检查任务。
func (r *Repository) CreateTask(ctx context.Context, task *CheckTaskModel) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// UpdateTask 更新任务字段。
func (r *Repository) UpdateTask(ctx context.Context, id int, values map[string]any) error {
	return r.db.WithContext(ctx).Model(&CheckTaskModel{}).Where("id = ?", id).Updates(values).Error
}

// CreateUploadLog 记录上传历史。
func (r *Repository) CreateUploadLog(ctx context.Context, log UploadLogModel) error {
	return r.db.WithContext(ctx).Create(&log).Error
}

// ListUploadLogs 返回上传记录。
func (r *Repository) ListUploadLogs(ctx context.Context, page, size int) ([]UploadLogModel, int64, error) {
	if page <= 0 {
		page = 1
	}
	if size < 0 || size > 100 {
		size = 10
	}
	query := r.db.WithContext(ctx).Model(&UploadLogModel{}).Order("created_at DESC")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []UploadLogModel
	if size > 0 {
		if err := query.Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
			return nil, 0, err
		}
	} else {
		if err := query.Find(&list).Error; err != nil {
			return nil, 0, err
		}
	}
	return list, total, nil
}

// ListErrorServerIDs 返回在指定时间范围内出现 error/fail 的服务器ID（可选按服务器类型过滤），并返回总数（去重）。
func (r *Repository) ListErrorServerIDs(ctx context.Context, serverType string, since time.Time, page, size int) ([]int, int64, error) {
	q := r.db.WithContext(ctx).Model(&EnvCheckRecordModel{}).
		Joins("JOIN servers ON servers.id = env_check_records.server_id").
		Where("LOWER(env_check_records.overall_result) IN ('error','fail')")
	if !since.IsZero() {
		q = q.Where("env_check_records.started_at >= ?", since)
	}
	if strings.TrimSpace(serverType) != "" {
		q = q.Where("servers.server_type = ?", strings.TrimSpace(serverType))
	}

	var total int64
	if err := q.Distinct("env_check_records.server_id").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}
	offset := (page - 1) * size

	var ids []int
	if err := q.Select("env_check_records.server_id").Distinct().Order("env_check_records.server_id DESC").Offset(offset).Limit(size).Pluck("env_check_records.server_id", &ids).Error; err != nil {
		return nil, 0, err
	}
	return ids, total, nil
}

// ListTasks 返回任务分页。
func (r *Repository) ListTasks(ctx context.Context, filters TaskFilters) ([]CheckTaskModel, int64, error) {
	query := r.db.WithContext(ctx).Model(&CheckTaskModel{})
	if filters.Status != "" {
		query = query.Where("task_status = ?", filters.Status)
	}
	if filters.TaskType != "" {
		query = query.Where("task_type = ?", filters.TaskType)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filters.PageSize > 0 {
		offset := (filters.Page - 1) * filters.PageSize
		query = query.Offset(offset).Limit(filters.PageSize)
	}
	var list []CheckTaskModel
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// FindTask 返回任务详情。
func (r *Repository) FindTask(ctx context.Context, id int) (*CheckTaskModel, error) {
	var task CheckTaskModel
	if err := r.db.WithContext(ctx).First(&task, id).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// TaskFilters 控制任务查询。
type TaskFilters struct {
	Page     int
	PageSize int
	Status   string
	TaskType string
}

// Normalize 设置默认分页。
func (f *TaskFilters) Normalize() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 10
	}
	f.Status = strings.TrimSpace(f.Status)
	f.TaskType = strings.TrimSpace(f.TaskType)
}
