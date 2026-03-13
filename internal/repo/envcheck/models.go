package envcheck

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"

	"gorm.io/datatypes"
)

// ServerModel 对应 servers 表。
type ServerModel struct {
	ID          int       `gorm:"column:id;primaryKey"`                            // 主键
	Name        string    `gorm:"column:name;size:191"`                            // 服务器名称
	IPAddress   string    `gorm:"column:ip_address;size:191;index:idx_servers_ip"` // IP 地址
	ServerType  string    `gorm:"column:server_type;size:64"`                      // 服务器类型
	Location    string    `gorm:"column:location;size:191"`                        // 服务器位置
	Status      string    `gorm:"column:status;size:64"`                           // 服务器状态
	CPUModel    string    `gorm:"column:cpu_model;size:191"`                       // CPU 型号
	CPUCores    int       `gorm:"column:cpu_cores"`                                // CPU 核心数
	TotalMemory int       `gorm:"column:total_memory"`                             // 总内存（GB）
	DiskCount   int       `gorm:"column:disk_count"`                               // 磁盘数量
	GPUCount    int       `gorm:"column:gpu_count"`                                // GPU 数量
	GPUModel    string    `gorm:"column:gpu_model;size:191"`                       // GPU 型号
	GPUMemory   string    `gorm:"column:gpu_memory;size:191"`                      // GPU 内存
	GPUDriver   string    `gorm:"column:gpu_driver_version;size:191"`              // GPU 驱动版本
	OSName      string    `gorm:"column:os_name;size:191"`                         // 操作系统名称
	OSVersion   string    `gorm:"column:os_version;size:191"`                      // 操作系统版本
	Kernel      string    `gorm:"column:kernel_version;size:191"`                  // 内核版本
	LastCheckAt time.Time `gorm:"column:last_check_at"`                            // 最后检查时间
	CreatedAt   time.Time `gorm:"column:created_at"`                               // 创建时间
	UpdatedAt   time.Time `gorm:"column:updated_at"`                               // 更新时间
	SSHPort     int       `gorm:"column:ssh_port"`                                 // SSH 端口
	SSHUsername string    `gorm:"column:ssh_username;size:191"`                    // SSH 用户名
	SSHPassword string    `gorm:"column:ssh_password;size:191"`                    // SSH 密码
}

func (ServerModel) TableName() string {
	return "servers"
}

// EnvCheckRecordModel 对应 env_check_records。
type EnvCheckRecordModel struct {
	ID            int               `gorm:"column:id;primaryKey"`                                               // 主键
	ServerID      int               `gorm:"column:server_id;index:idx_records_server_type,priority:1"`          // 服务器 ID
	CheckType     string            `gorm:"column:check_type;size:64;index:idx_records_server_type,priority:2"` // 检查类型
	CheckStatus   string            `gorm:"column:check_status;size:64"`                                        // 检查状态
	OverallResult string            `gorm:"column:overall_result;size:64"`                                      // 总体结果
	CheckDetails  datatypes.JSONMap `gorm:"column:check_details"`                                               // 检查详情
	ErrorMessage  string            `gorm:"column:error_message;size:191"`                                      // 错误信息
	CheckDuration int               `gorm:"column:check_duration"`                                              // 检查持续时间
	StartedAt     time.Time         `gorm:"column:started_at"`                                                  // 开始时间
	CompletedAt   *time.Time        `gorm:"column:completed_at"`                                                // 完成时间
	CreatedAt     time.Time         `gorm:"column:created_at"`                                                  // 创建时间
	UpdatedAt     time.Time         `gorm:"column:updated_at"`                                                  // 更新时间
	Server        ServerModel       `gorm:"-"`                                                                  // 服务器
}

func (EnvCheckRecordModel) TableName() string {
	return "env_check_records"
}

// CheckConfigModel 映射 check_configs。
type CheckConfigModel struct {
	ID          int               `gorm:"column:id;primaryKey"`                                                // 主键
	ConfigName  string            `gorm:"column:config_name;size:191"`                                         // 配置名称
	ServerType  string            `gorm:"column:server_type;size:64;index:idx_configs_type_active,priority:1"` // 服务器类型
	Description string            `gorm:"column:description;size:191"`                                         // 描述
	CheckItems  datatypes.JSONMap `gorm:"column:check_items;type:json"`                                        // 检查项
	IsActive    bool              `gorm:"column:is_active;index:idx_configs_type_active,priority:2"`           // 是否激活
	CreatedBy   string            `gorm:"column:created_by;size:191"`                                          // 创建者
	CreatedAt   time.Time         `gorm:"column:created_at"`                                                   // 创建时间
	UpdatedAt   time.Time         `gorm:"column:updated_at"`                                                   // 更新时间
}

func (CheckConfigModel) TableName() string {
	return "check_configs"
}

// GPUCheckResultModel 对应 gpu_check_results。
type GPUCheckResultModel struct {
	ID             int               `gorm:"column:id;primaryKey"`                                                  // 主键
	ServerID       int               `gorm:"column:server_id;index:idx_gpu_results_server_case,priority:1"`         // 服务器 ID
	CheckType      string            `gorm:"column:check_type;size:64"`                                             // 检查类型
	CaseName       string            `gorm:"column:case_name;size:64;index:idx_gpu_results_server_case,priority:2"` // 用例名称
	CaseResult     string            `gorm:"column:case_result;size:64"`                                            // 用例结果
	ResultMessage  datatypes.JSONMap `gorm:"column:result_message"`                                                 // 结果消息
	ValueDetail    datatypes.JSONMap `gorm:"column:value_from_collected_detail"`
	StartTime      *time.Time        `gorm:"column:start_time"`               // 开始时间
	FinishTime     *time.Time        `gorm:"column:finish_time"`              // 完成时间
	Duration       string            `gorm:"column:duration_time;size:64"`    // 持续时间
	CreatedAt      time.Time         `gorm:"column:created_at"`               // 创建时间
	ResultCode     string            `gorm:"column:result_code;size:64"`      // 结果代码
	CheckTypeExtra string            `gorm:"column:check_type_extra;size:64"` // 检查类型额外信息
}

func (GPUCheckResultModel) TableName() string {
	return "gpu_check_results"
}

// DeviceInfoModel 映射 device_info。
type DeviceInfoModel struct {
	ID          int       `gorm:"column:id;primaryKey"`
	Hostname    string    `gorm:"column:hostname;size:191"`
	DeviceName  string    `gorm:"column:device_name;size:191"`  // 设备名称
	DeviceRole  string    `gorm:"column:device_role;size:64"`   // 设备角色
	DeviceUsage string    `gorm:"column:device_usage;size:64"`  // 设备用途
	DeviceModel string    `gorm:"column:device_model;size:191"` // 设备型号
	Cabinet     string    `gorm:"column:cabinet;size:191"`      // 机柜
	UPosition   int       `gorm:"column:u_position"`            // U 位置
	BMCIP       string    `gorm:"column:bmc_ip;size:191"`       // BMC IP
	BusinessIP  string    `gorm:"column:business_ip;size:191"`  // 业务 IP
	IB0IP       string    `gorm:"column:ib0_ip;size:191"`       // IB0 IP
	Roce0IP     string    `gorm:"column:roce0_ip;size:191"`     // Roce0 IP
	OSVersion   string    `gorm:"column:os_version;size:191"`   // 操作系统版本
	LoginMethod string    `gorm:"column:login_method;size:64"`  // 登录方法
	Sequence    int       `gorm:"column:sequence"`              // 序列
	CoordinateX float64   `gorm:"column:coordinate_x"`          // X 坐标
	CoordinateY float64   `gorm:"column:coordinate_y"`          // Y 坐标
	CoordinateZ float64   `gorm:"column:coordinate_z"`          // Z 坐标
	CreatedAt   time.Time `gorm:"column:created_at"`            // 创建时间
	UpdatedAt   time.Time `gorm:"column:updated_at"`            // 更新时间
}

func (DeviceInfoModel) TableName() string {
	return "device_info"
}

// ConfigSummaryRow 用于统计配置数量。
type ConfigSummaryRow struct {
	ServerType string
	Total      int64
	Active     int64
}

// UploadLogModel 记录上传历史。
type UploadLogModel struct {
	ID        int               `gorm:"column:id;primaryKey"`                                 // 主键
	FileName  string            `gorm:"column:file_name;size:191;index:idx_upload_logs_file"` // 文件名
	FileType  string            `gorm:"column:file_type;size:64"`                             // 文件类型
	Status    string            `gorm:"column:status;size:64"`                                // 状态
	Summary   datatypes.JSONMap `gorm:"column:summary"`                                       // 摘要
	CreatedAt time.Time         `gorm:"column:created_at"`                                    // 创建时间
	UpdatedAt time.Time         `gorm:"column:updated_at"`                                    // 更新时间
}

func (UploadLogModel) TableName() string {
	return "env_check_upload_logs"
}

// CheckTaskModel 映射 check_tasks。
type CheckTaskModel struct {
	ID              int              `gorm:"column:id;primaryKey"`                                    // 主键
	TaskName        string           `gorm:"column:task_name;size:191"`                               // 任务名称
	TaskType        string           `gorm:"column:task_type;size:64"`                                // 任务类型
	TargetType      string           `gorm:"column:target_type;size:64"`                              // 目标类型
	TargetServers   datatypes.JSON   `gorm:"column:target_servers;type:json"`                         // 目标服务器
	TargetSwitches  datatypes.JSON   `gorm:"column:target_switches;type:json"`                        // 目标交换机
	CheckConfigID   int              `gorm:"column:check_config_id"`                                  // 检查配置 ID
	TaskStatus      string           `gorm:"column:task_status;size:64;index:idx_check_tasks_status"` // 任务状态
	Progress        int              `gorm:"column:progress"`                                         // 进度
	TotalTargets    int              `gorm:"column:total_targets"`                                    // 总目标数
	CompletedTarget int              `gorm:"column:completed_targets"`                                // 已完成目标数
	PassedTargets   int              `gorm:"column:passed_targets"`                                   // 已通过目标数
	FailedTargets   int              `gorm:"column:failed_targets"`                                   // 已失败目标数
	ErrorTargets    int              `gorm:"column:error_targets"`                                    // 已错误目标数
	ScheduledAt     *time.Time       `gorm:"column:scheduled_at"`                                     // 计划时间
	StartedAt       *time.Time       `gorm:"column:started_at"`                                       // 开始时间
	CompletedAt     *time.Time       `gorm:"column:completed_at"`                                     // 完成时间
	CreatedBy       string           `gorm:"column:created_by;size:191"`                              // 创建者
	CreatedAt       time.Time        `gorm:"column:created_at"`                                       // 创建时间
	UpdatedAt       time.Time        `gorm:"column:updated_at"`                                       // 更新时间
	CheckConfig     CheckConfigModel `gorm:"foreignKey:check_config_id;references:id"`                // 检查配置
}

func (CheckTaskModel) TableName() string {
	return "check_tasks"
}

func init() {
	migrator.RegisterAutoMigrate("servers", &ServerModel{})
	migrator.RegisterAutoMigrate("env_check_records", &EnvCheckRecordModel{})
	migrator.RegisterAutoMigrate("check_configs", &CheckConfigModel{})
	migrator.RegisterAutoMigrate("gpu_check_results", &GPUCheckResultModel{})
	migrator.RegisterAutoMigrate("device_info", &DeviceInfoModel{})
	migrator.RegisterAutoMigrate("env_check_upload_logs", &UploadLogModel{})
	migrator.RegisterAutoMigrate("check_tasks", &CheckTaskModel{})
}
