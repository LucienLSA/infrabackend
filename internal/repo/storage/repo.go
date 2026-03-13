package storage

import (
	"context"

	"gorm.io/gorm"
)

// Repository 负责存储服务器及关联设备信息。
type Repository struct {
    db *gorm.DB
}

// NewRepository 创建仓储。
func NewRepository(db *gorm.DB) *Repository {
    return &Repository{db: db}
}

func (r *Repository) DeviceInfos(ctx context.Context, roles []string) ([]DeviceInfo, error) {
    var list []DeviceInfo
    if err := r.db.WithContext(ctx).Where("device_role IN ?", roles).Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}

func (r *Repository) DeviceByID(ctx context.Context, id int) (DeviceInfo, error) {
    var device DeviceInfo
    err := r.db.WithContext(ctx).First(&device, id).Error
    return device, err
}

func (r *Repository) DeviceByIP(ctx context.Context, ip string) (DeviceInfo, error) {
    var device DeviceInfo
    err := r.db.WithContext(ctx).Where("business_ip = ? OR manage_ip = ?", ip, ip).First(&device).Error
    return device, err
}

func (r *Repository) StorageByIPs(ctx context.Context, ips []string) (map[string]StorageServerModel, error) {
    var list []StorageServerModel
    if err := r.db.WithContext(ctx).Where("ip_address IN ?", ips).Find(&list).Error; err != nil {
        return nil, err
    }
    result := make(map[string]StorageServerModel, len(list))
    for _, item := range list {
        result[item.IPAddress] = item
    }
    return result, nil
}

func (r *Repository) AllStorages(ctx context.Context) ([]StorageServerModel, error) {
    var list []StorageServerModel
    if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
        return nil, err
    }
    return list, nil
}

func (r *Repository) StorageByIP(ctx context.Context, ip string) (*StorageServerModel, error) {
    var model StorageServerModel
    if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).First(&model).Error; err != nil {
        return nil, err
    }
    return &model, nil
}

func (r *Repository) FindByIP(ctx context.Context, ip string) (*StorageServerModel, error) {
    var model StorageServerModel
    if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).First(&model).Error; err != nil {
        return nil, err
    }
    return &model, nil
}

func (r *Repository) StorageByID(ctx context.Context, id int) (*StorageServerModel, error) {
    var model StorageServerModel
    if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
        return nil, err
    }
    return &model, nil
}

func (r *Repository) Upsert(ctx context.Context, model *StorageServerModel) error {
    return r.db.WithContext(ctx).Save(model).Error
}
