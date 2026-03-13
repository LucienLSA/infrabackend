package serverlist

import (
	"context"

	"gorm.io/gorm"
)

// Repository 负责查询服务器及设备信息。
type Repository struct {
	db *gorm.DB
}

// NewRepository 创建仓储实例。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// DeviceInfosByRoles 查询符合角色的设备信息。
func (r *Repository) DeviceInfosByRoles(ctx context.Context, roles []string) ([]DeviceInfo, error) {
	var list []DeviceInfo
	if err := r.db.WithContext(ctx).
		Where("device_role IN ?", roles).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// DeviceInfoByID 按主键查询单台设备信息。
func (r *Repository) DeviceInfoByID(ctx context.Context, id int) (DeviceInfo, error) {
	var info DeviceInfo
	if err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&info).Error; err != nil {
		return DeviceInfo{}, err
	}
	return info, nil
}

// GpuServersByIPs 查询 GPU 服务器。
func (r *Repository) GpuServersByIPs(ctx context.Context, ips []string) (map[string]GpuServer, error) {
	var list []GpuServer
	if err := r.db.WithContext(ctx).
		Where("ip_address IN ?", ips).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return mapByIP(list), nil
}

// CpuServersByIPs 查询 CPU 服务器。
func (r *Repository) CpuServersByIPs(ctx context.Context, ips []string) (map[string]CpuServer, error) {
	var list []CpuServer
	if err := r.db.WithContext(ctx).
		Where("ip_address IN ?", ips).
		Find(&list).Error; err != nil {
		return nil, err
	}
	result := make(map[string]CpuServer, len(list))
	for _, item := range list {
		result[item.IPAddress] = item
	}
	return result, nil
}

// StorageServersByIPs 查询存储服务器。
func (r *Repository) StorageServersByIPs(ctx context.Context, ips []string) (map[string]StorageServer, error) {
	var list []StorageServer
	if err := r.db.WithContext(ctx).
		Where("ip_address IN ?", ips).
		Find(&list).Error; err != nil {
		return nil, err
	}
	result := make(map[string]StorageServer, len(list))
	for _, item := range list {
		result[item.IPAddress] = item
	}
	return result, nil
}

func mapByIP(list []GpuServer) map[string]GpuServer {
	res := make(map[string]GpuServer, len(list))
	for _, item := range list {
		res[item.IPAddress] = item
	}
	return res
}

// AllGpuServers 返回所有 GPU 服务器。
func (r *Repository) AllGpuServers(ctx context.Context) ([]GpuServer, error) {
    var list []GpuServer
    if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}

// AllCpuServers 返回所有 CPU 服务器。
func (r *Repository) AllCpuServers(ctx context.Context) ([]CpuServer, error) {
    var list []CpuServer
    if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}

// AllStorageServers 返回所有存储服务器。
func (r *Repository) AllStorageServers(ctx context.Context) ([]StorageServer, error) {
    var list []StorageServer
    if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}