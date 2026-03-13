package storage

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

// DeviceInfo 缩减字段映射。
type DeviceInfo struct {
	ID         int    `gorm:"column:id;primaryKey"`
	Role       string `gorm:"column:device_role;size:64;index:idx_device_role"`
	Hostname   string `gorm:"column:hostname;size:191;index:idx_device_hostname"`
	Name       string `gorm:"column:device_name;size:191"`
	Rack       string `gorm:"column:cabinet;size:191"`
	UPosition  int    `gorm:"column:u_position"`
	BusinessIP string `gorm:"column:business_ip;size:191"`
	ManageIP   string `gorm:"column:manage_ip;size:191"`
	OSVersion  string `gorm:"column:os_version;size:191"`
}

func (DeviceInfo) TableName() string {
	return "device_info"
}

// StorageServerModel 映射 storage_servers。
type StorageServerModel struct {
	ID                int       `gorm:"column:id;primaryKey"`                            // 主键ID
	Name              string    `gorm:"column:name"`                                     // 存储服务器名称
	IPAddress         string    `gorm:"column:ip_address;size:191;index:idx_storage_ip"` // IP地址
	Status            string    `gorm:"column:status;size:64;index:idx_storage_status"`  // 状态
	StorageType       string    `gorm:"column:storage_type"`                             // 存储类型
	TotalCapacity     string    `gorm:"column:total_capacity"`                           // 总容量
	UsedCapacity      string    `gorm:"column:used_capacity"`                            // 已用容量
	AvailableCapacity string    `gorm:"column:available_capacity"`                       // 可用容量
	OS                string    `gorm:"column:os"`                                       // 操作系统
	Kernel            string    `gorm:"column:kernel"`                                   // 内核版本
	CPUModel          string    `gorm:"column:cpu_model"`                                // CPU型号
	CPUCores          int       `gorm:"column:cpu_cores"`                                // CPU核心数
	TotalMemory       string    `gorm:"column:total_memory"`                             // 总内存
	CPUUsage          string    `gorm:"column:cpu_usage"`                                // CPU使用率
	MemoryUsage       string    `gorm:"column:memory_usage"`                             // 内存使用率
	Temperature       string    `gorm:"column:temperature"`                              // 温度
	IOPS              string    `gorm:"column:iops"`                                     // IOPS
	Throughput        string    `gorm:"column:throughput"`                               // 吞吐量
	Latency           string    `gorm:"column:latency"`                                  // 延迟
	PowerStatus       string    `gorm:"column:power_status"`                             // 电源状态
	LastUpdate        time.Time `gorm:"column:last_update"`                              // 最后更新时间
	SSHUsername       string    `gorm:"column:ssh_username"`                             // SSH用户名
	SSHPassword       string    `gorm:"column:ssh_password"`                             // SSH密码
	SSHPort           int       `gorm:"column:ssh_port"`                                 // SSH端口
}

func (StorageServerModel) TableName() string {
	return "storage_servers"
}

func init() {
	migrator.RegisterAutoMigrate("device_info", &DeviceInfo{})
	migrator.RegisterAutoMigrate("storage_servers", &StorageServerModel{})
}
