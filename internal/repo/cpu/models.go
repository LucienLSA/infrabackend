package cpu

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

// ServerModel 映射 cpu_servers 表。
type ServerModel struct {
	ID             int       `gorm:"column:id;primaryKey"`
	DeviceInfoID   int       `gorm:"column:device_info_id;index"`                      // 关联到 device_info 表的 ID
	Name           string    `gorm:"column:name;size:191"`                             // 名称
	IPAddress      string    `gorm:"column:ip_address;size:191;index:idx_cpu_ip_repo"` // IP地址
	Status         string    `gorm:"column:status;size:64;index:idx_cpu_status_repo"`  // 状态
	CPUModel       string    `gorm:"column:cpu_model;size:191"`                        // CPU型号
	CPUCores       int       `gorm:"column:cpu_cores"`                                 // CPU核心数
	Memory         string    `gorm:"column:memory;size:191"`                           // 内存
	Location       string    `gorm:"column:location;size:191"`                         // 位置
	LastUpdate     time.Time `gorm:"column:last_update"`                               // 最后更新时间
	OS             string    `gorm:"column:os;size:191"`                               // 操作系统
	Kernel         string    `gorm:"column:kernel;size:191"`                           // 内核版本
	TotalMemory    string    `gorm:"column:total_memory;size:191"`                     // 总内存
	DiskCount      int       `gorm:"column:disk_count"`                                // 磁盘数量
	CPUUsage       string    `gorm:"column:cpu_usage;size:191"`                        // CPU占用率
	MemoryUsage    string    `gorm:"column:memory_usage;size:191"`                     // 内存占用率
	DiskUsage      string    `gorm:"column:disk_usage;size:191"`                       // 磁盘占用率
	LoadAverage    string    `gorm:"column:load_average;size:191"`                     // 负载平均值
	Uptime         string    `gorm:"column:uptime;size:191"`                           // 系统运行时间
	NetworkInfo    string    `gorm:"column:network_info;size:191"`                     // 网络信息
	ProcessesCount int       `gorm:"column:processes_count"`                           // 进程数量
	Temperature    string    `gorm:"column:temperature;size:191"`                      // 温度
	PowerStatus    string    `gorm:"column:power_status;size:64"`                      // 电源状态
	ServicesStatus string    `gorm:"column:services_status;size:191"`                  // 服务状态
	Description    string    `gorm:"column:description;size:191"`                      // 描述
	SSHUsername    string    `gorm:"column:ssh_username;size:191"`                     // SSH用户名
	SSHPassword    string    `gorm:"column:ssh_password;size:191"`                     // SSH密码
	SSHPort        int       `gorm:"column:ssh_port"`

	// Out-of-band management fields
	OobIP       string `gorm:"column:oob_ip;size:191"`       // 带外管理IP
	OobUsername string `gorm:"column:oob_username;size:191"` // 带外管理用户名
	OobPassword string `gorm:"column:oob_password;size:191"` // 带外管理密码

	// GPU-specific fields (using nullable fields for compatibility)
	GPUType  string `gorm:"column:gpu_type;size:191"` // nvidia;huawei;muxi;biren
	GPUCount int    `gorm:"column:gpu_count"`
	GPUModel string `gorm:"column:gpu_model;size:191"`
	GPUUsage string `gorm:"column:gpu_usage;size:191"` // GPU 使用率
	CPUInfo  string `gorm:"column:cpu_info;size:191"`  // Alternative CPU info field

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (ServerModel) TableName() string {
	return "cpu_servers"
}

func init() {
	migrator.RegisterAutoMigrate("cpu_servers", &ServerModel{})
}
