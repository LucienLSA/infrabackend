package connection

import (
	"aidoc-backend/internal/pkg/migrator"
	"time"
)

// ConnectionInfoModel 对应 connection_info 表。
type ConnectionInfoModel struct {
	ID             int       `gorm:"column:id;primaryKey"`
	LocalDevice    string    `gorm:"column:local_device;size:191;index:idx_conn_local_device"`   // 本端设备
	LocalPort      string    `gorm:"column:local_port;size:191"`                                 // 本端端口
	LocalRack      string    `gorm:"column:local_rack;size:191"`                                 // 本端机柜
	RemoteDevice   string    `gorm:"column:remote_device;size:191;index:idx_conn_remote_device"` // 对端设备
	RemotePort     string    `gorm:"column:remote_port;size:191"`                                // 对端端口
	RemoteRack     string    `gorm:"column:remote_rack;size:191"`                                // 对端机柜
	MeasureLength  float64   `gorm:"column:measure_length"`                                      // 测量长度
	MatchLength    float64   `gorm:"column:match_length"`                                        // 匹配长度
	X1             float64   `gorm:"column:X1"`                                                  // 本端X坐标
	Y1             float64   `gorm:"column:Y1"`                                                  // 本端Y坐标
	Z1             float64   `gorm:"column:Z1"`                                                  // 本端Z坐标
	X2             float64   `gorm:"column:X2"`                                                  // 对端X坐标
	Y2             float64   `gorm:"column:Y2"`                                                  // 对端Y坐标
	Z2             float64   `gorm:"column:Z2"`                                                  // 对端Z坐标
	Distance       float64   `gorm:"column:distance"`                                            // 测量距离
	Length1        float64   `gorm:"column:length1"`                                             // 线缆长度1
	Length2        float64   `gorm:"column:length2"`                                             // 线缆长度2
	CableID        string    `gorm:"column:cable_id;size:191;index:idx_conn_cable_id"`           // 线缆编号
	ConnectionType string    `gorm:"column:connection_type;size:191"`                            // 连接类型
	Status         string    `gorm:"column:status;size:191"`                                     // 状态
	CreatedAt      time.Time `gorm:"column:created_at"`                                          // 创建时间
}

func (ConnectionInfoModel) TableName() string {
	return "connection_info"
}

// PortInfoModel 对应 port_info 表。
type PortInfoModel struct {
	ID         int       `gorm:"column:id;primaryKey"`
	DeviceName string    `gorm:"column:device_name;size:191;index:idx_port_device_name"` // 设备名称
	PortName   string    `gorm:"column:port_name;size:191;index:idx_port_port_name"`     // 端口名称
	PortType   string    `gorm:"column:port_type"`                                       // 端口类型
	Status     string    `gorm:"column:status"`                                          // 状态
	PeerDevice string    `gorm:"column:peer_device"`                                     // 对端设备
	PeerPort   string    `gorm:"column:peer_port"`                                       // 对端端口
	CreatedAt  time.Time `gorm:"column:created_at"`                                      // 创建时间
}

func (PortInfoModel) TableName() string {
	return "port_info"
}

// CableInfoModel 对应 cable_info 表。
type CableInfoModel struct {
	ID           int       `gorm:"column:id;primaryKey"`
	CableID      string    `gorm:"column:cable_id;size:191;index:idx_cable_id"` // 线缆编号
	CableType    string    `gorm:"column:cable_type"`                           // 线缆类型
	Length       float64   `gorm:"column:length"`                               // 线缆长度
	Status       string    `gorm:"column:status"`                               // 状态
	LocalDevice  string    `gorm:"column:local_device"`                         // 本端设备
	LocalPort    string    `gorm:"column:local_port"`                           // 本端端口
	RemoteDevice string    `gorm:"column:remote_device"`                        // 对端设备
	RemotePort   string    `gorm:"column:remote_port"`                          // 对端端口
	CreatedAt    time.Time `gorm:"column:created_at"`                           // 创建时间
}

func (CableInfoModel) TableName() string {
	return "cable_info"
}

// DeviceInfoModel 映射 device_info 表。
type DeviceInfoModel struct {
	ID         int       `gorm:"column:id;primaryKey"`
	DeviceName string    `gorm:"column:device_name;size:191"` // 设备名称
	Role       string    `gorm:"column:role"`                 // 角色
	Rack       string    `gorm:"column:rack"`                 // 机柜
	X          float64   `gorm:"column:X"`                    // X坐标
	Y          float64   `gorm:"column:Y"`                    // Y坐标
	Z          float64   `gorm:"column:Z"`                    // Z坐标
	CreatedAt  time.Time `gorm:"column:created_at"`           // 创建时间
}

func (DeviceInfoModel) TableName() string {
	return "device_info"
}

func init() {
	migrator.RegisterAutoMigrate("connection_info", &ConnectionInfoModel{})
	migrator.RegisterAutoMigrate("port_info", &PortInfoModel{})
	migrator.RegisterAutoMigrate("cable_info", &CableInfoModel{})
	migrator.RegisterAutoMigrate("device_info", &DeviceInfoModel{})
}
