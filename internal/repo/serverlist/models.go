package serverlist

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

// DeviceInfo 映射 device_info 表，仅保留需要的字段。
type DeviceInfo struct {
	ID           int       `gorm:"column:id;primaryKey"`
	DeviceRole   string    `gorm:"column:device_role;size:64"`
	Hostname     string    `gorm:"column:hostname;size:191"`
	DeviceName   string    `gorm:"column:device_name;size:191"`
	Cabinet      string    `gorm:"column:cabinet;size:191"`
	BusinessIP   string    `gorm:"column:business_ip;size:191"`
	ManageIP     string    `gorm:"column:manage_ip;size:191"`
	OperationSys string    `gorm:"column:os_version;size:191"`
	CreatedAt    time.Time `gorm:"column:created_at"` // 创建时间
	UpdatedAt    time.Time `gorm:"column:updated_at"` // 更新时间
}

// TableName 指定 device_info 表。
func (DeviceInfo) TableName() string {
	return "device_info"
}

// GpuServer 映射 gpu_servers 表需要的字段。
type GpuServer struct {
	ID             int       `gorm:"column:id;primaryKey"`        // 主键
	DeviceInfoID   int       `gorm:"column:device_info_id;index"` // 关联到 device_info 表的 ID
	Name           string    `gorm:"column:name"`                 // 服务器名称
	IPAddress      string    `gorm:"column:ip_address;size:191"`  // IP 地址
	Status         string    `gorm:"column:status;size:64"`       // 状态
	CPUModel       string    `gorm:"column:cpu_model"`            // CPU 型号
	CPUCores       int       `gorm:"column:cpu_cores"`            // CPU 核心数
	Memory         string    `gorm:"column:memory"`               // 内存
	Location       string    `gorm:"column:location"`             // 位置
	LastUpdate     time.Time `gorm:"column:last_update"`          // 最后更新时间
	OS             string    `gorm:"column:os"`                   // 操作系统
	Kernel         string    `gorm:"column:kernel"`               // 内核版本
	TotalMemory    string    `gorm:"column:total_memory"`         // 总内存
	DiskCount      int       `gorm:"column:disk_count"`           // 磁盘数量
	CPUUsage       string    `gorm:"column:cpu_usage"`            // CPU 占用率
	MemoryUsage    string    `gorm:"column:memory_usage"`         // 内存占用率
	DiskUsage      string    `gorm:"column:disk_usage"`           // 磁盘占用率
	LoadAverage    string    `gorm:"column:load_average"`         // 负载平均值
	Uptime         string    `gorm:"column:uptime"`               // 系统运行时间
	NetworkInfo    string    `gorm:"column:network_info"`         // 网络信息
	ProcessesCount int       `gorm:"column:processes_count"`      // 进程数量
	Temperature    string    `gorm:"column:temperature"`          // 温度
	PowerStatus    string    `gorm:"column:power_status"`         // 电源状态
	ServicesStatus string    `gorm:"column:services_status"`      // 服务状态
	Description    string    `gorm:"column:description"`          // 描述
	SSHUsername    string    `gorm:"column:ssh_username"`         // SSH 用户名
	SSHPassword    string    `gorm:"column:ssh_password"`         // SSH 密码
	SSHPort        int       `gorm:"column:ssh_port"`             // SSH 端口

	// Out-of-band management fields
	OobIP       string `gorm:"column:oob_ip"`       // 带外管理IP
	OobUsername string `gorm:"column:oob_username"` // 带外管理用户名
	OobPassword string `gorm:"column:oob_password"` // 带外管理密码

	GPUType       string `gorm:"column:gpu_type"`       // GPU 类型
	GPUCount      int    `gorm:"column:gpu_count"`      // GPU 数量
	GPUModel      string `gorm:"column:gpu_model"`      // GPU 型号
	GPUUsage      string `gorm:"column:gpu_usage"`      // GPU 使用率
	CPUInfo       string `gorm:"column:cpu_info"`       // CPU 信息
	DriverVersion string `gorm:"column:driver_version"` // 驱动版本
	CudaVersion   string `gorm:"column:cuda_version"`   // CUDA 版本

	// 关联
	DeviceInfo DeviceInfo `gorm:"foreignKey:DeviceInfoID"` // 关联到 device_info 表
}

func (GpuServer) TableName() string {
	return "gpu_servers"
}

// CpuServer 映射 cpu_servers 表需要字段。
type CpuServer struct {
	ID             int       `gorm:"column:id;primaryKey"`        // 主键
	DeviceInfoID   int       `gorm:"column:device_info_id;index"` // 关联到 device_info 表的 ID
	Name           string    `gorm:"column:name"`                 // 服务器名称
	IPAddress      string    `gorm:"column:ip_address;size:191"`  // IP 地址
	Status         string    `gorm:"column:status;size:64"`       // 状态
	CPUModel       string    `gorm:"column:cpu_model"`            // CPU 型号
	CPUCores       int       `gorm:"column:cpu_cores"`            // CPU 核心数
	Memory         string    `gorm:"column:memory"`               // 内存
	Location       string    `gorm:"column:location"`             // 位置
	LastUpdate     time.Time `gorm:"column:last_update"`          // 最后更新时间
	OS             string    `gorm:"column:os"`                   // 操作系统
	Kernel         string    `gorm:"column:kernel"`               // 内核版本
	TotalMemory    string    `gorm:"column:total_memory"`         // 总内存
	DiskCount      int       `gorm:"column:disk_count"`           // 磁盘数量
	CPUUsage       string    `gorm:"column:cpu_usage"`            // CPU 占用率
	MemoryUsage    string    `gorm:"column:memory_usage"`         // 内存占用率
	DiskUsage      string    `gorm:"column:disk_usage"`           // 磁盘占用率
	LoadAverage    string    `gorm:"column:load_average"`         // 负载平均值
	Uptime         string    `gorm:"column:uptime"`               // 系统运行时间
	NetworkInfo    string    `gorm:"column:network_info"`         // 网络信息
	ProcessesCount int       `gorm:"column:processes_count"`      // 进程数量
	Temperature    string    `gorm:"column:temperature"`          // 温度
	PowerStatus    string    `gorm:"column:power_status"`         // 电源状态
	ServicesStatus string    `gorm:"column:services_status"`      // 服务状态
	Description    string    `gorm:"column:description"`          // 描述
	SSHUsername    string    `gorm:"column:ssh_username"`         // SSH 用户名
	SSHPassword    string    `gorm:"column:ssh_password"`         // SSH 密码
	SSHPort        int       `gorm:"column:ssh_port"`             // SSH 端口

	// Out-of-band management fields
	OobIP       string `gorm:"column:oob_ip"`       // 带外管理IP
	OobUsername string `gorm:"column:oob_username"` // 带外管理用户名
	OobPassword string `gorm:"column:oob_password"` // 带外管理密码

	GPUType  string `gorm:"column:gpu_type"`  // GPU 类型 (for unified model)
	GPUCount int    `gorm:"column:gpu_count"` // GPU 数量
	GPUModel string `gorm:"column:gpu_model"` // GPU 型号
	CPUInfo  string `gorm:"column:cpu_info"`  // CPU 信息

	// 关联
	DeviceInfo DeviceInfo `gorm:"foreignKey:DeviceInfoID"` // 关联到 device_info 表
}

func (CpuServer) TableName() string {
	return "cpu_servers"
}

// StorageServer 映射 storage_servers。
type StorageServer struct {
	ID             int       `gorm:"column:id;primaryKey"`        // 主键
	DeviceInfoID   int       `gorm:"column:device_info_id;index"` // 关联到 device_info 表的 ID
	Name           string    `gorm:"column:name"`                 // 服务器名称
	IPAddress      string    `gorm:"column:ip_address;size:191"`  // IP 地址
	Status         string    `gorm:"column:status;size:64"`       // 状态
	CPUModel       string    `gorm:"column:cpu_model"`            // CPU 型号
	CPUCores       int       `gorm:"column:cpu_cores"`            // CPU 核心数
	Memory         string    `gorm:"column:memory"`               // 内存
	Location       string    `gorm:"column:location"`             // 位置
	LastUpdate     time.Time `gorm:"column:last_update"`          // 最后更新时间
	OS             string    `gorm:"column:os"`                   // 操作系统
	Kernel         string    `gorm:"column:kernel"`               // 内核版本
	TotalMemory    string    `gorm:"column:total_memory"`         // 总内存
	DiskCount      int       `gorm:"column:disk_count"`           // 磁盘数量
	CPUUsage       string    `gorm:"column:cpu_usage"`            // CPU 占用率
	MemoryUsage    string    `gorm:"column:memory_usage"`         // 内存占用率
	DiskUsage      string    `gorm:"column:disk_usage"`           // 磁盘占用率
	LoadAverage    string    `gorm:"column:load_average"`         // 负载平均值
	Uptime         string    `gorm:"column:uptime"`               // 系统运行时间
	NetworkInfo    string    `gorm:"column:network_info"`         // 网络信息
	ProcessesCount int       `gorm:"column:processes_count"`      // 进程数量
	Temperature    string    `gorm:"column:temperature"`          // 温度
	PowerStatus    string    `gorm:"column:power_status"`         // 电源状态
	ServicesStatus string    `gorm:"column:services_status"`      // 服务状态
	Description    string    `gorm:"column:description"`          // 描述
	SSHUsername    string    `gorm:"column:ssh_username"`         // SSH 用户名
	SSHPassword    string    `gorm:"column:ssh_password"`         // SSH 密码
	SSHPort        int       `gorm:"column:ssh_port"`             // SSH 端口

	GPUType  string `gorm:"column:gpu_type"`  // GPU 类型 (for unified model)
	GPUCount int    `gorm:"column:gpu_count"` // GPU 数量
	GPUModel string `gorm:"column:gpu_model"` // GPU 型号
	CPUInfo  string `gorm:"column:cpu_info"`  // CPU 信息

	TotalCapacity  string `gorm:"column:total_capacity"`     // 总容量
	ManagementIP   string `gorm:"column:management_ip"`      // 管理IP
	BusinessIP     string `gorm:"column:business_ip"`        // 业务IP
	AvailableSpace string `gorm:"column:available_capacity"` // 可用容量

	// 关联
	DeviceInfo DeviceInfo `gorm:"foreignKey:DeviceInfoID"` // 关联到 device_info 表
}

func (StorageServer) TableName() string {
	return "storage_servers"
}

func init() {
	migrator.RegisterAutoMigrate("device_info", &DeviceInfo{})
	migrator.RegisterAutoMigrate("gpu_servers", &GpuServer{})
	migrator.RegisterAutoMigrate("cpu_servers", &CpuServer{})
	migrator.RegisterAutoMigrate("storage_servers", &StorageServer{})
}
