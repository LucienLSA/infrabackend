package connection

// UploadResult 表示上传端接表后的结果。
type UploadResult struct {
	ParseResult map[string]any `json:"parse_result"`
	SaveResult  map[string]any `json:"save_result"`
}

// Connection 表示连接记录。
type Connection struct {
	ID             int     `json:"id"`
	LocalDevice    string  `json:"local_device"`
	LocalPort      string  `json:"local_port"`
	LocalRack      string  `json:"local_rack"`
	RemoteDevice   string  `json:"remote_device"`
	RemotePort     string  `json:"remote_port"`
	RemoteRack     string  `json:"remote_rack"`
	CableID        string  `json:"cable_id"`
	ConnectionType string  `json:"connection_type"`
	Status         string  `json:"status"`
	MeasuredLength float64 `json:"measured_length"`
	MatchedLength  float64 `json:"matched_length"`
	CreatedAt      string  `json:"created_at"`
}

// PageResult 表示分页输出。
type PageResult struct {
	List     any `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// Port 描述端口信息。
type Port struct {
	ID         int    `json:"id"`
	DeviceName string `json:"device_name"`
	PortName   string `json:"port_name"`
	PortType   string `json:"port_type"`
	Status     string `json:"status"`
	PeerDevice string `json:"peer_device"`
	PeerPort   string `json:"peer_port"`
	CreatedAt  string `json:"created_at"`
}

// Cable 描述线缆信息。
type Cable struct {
	ID           int     `json:"id"`
	CableID      string  `json:"cable_id"`
	CableType    string  `json:"cable_type"`
	Length       float64 `json:"length"`
	Status       string  `json:"status"`
	LocalDevice  string  `json:"local_device"`
	LocalPort    string  `json:"local_port"`
	RemoteDevice string  `json:"remote_device"`
	RemotePort   string  `json:"remote_port"`
	CreatedAt    string  `json:"created_at"`
}

// Device 描述设备信息。
type Device struct {
	ID         int     `json:"id"`
	DeviceName string  `json:"device_name"`
	Role       string  `json:"role"`
	Rack       string  `json:"rack"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Z          float64 `json:"z"`
	CreatedAt  string  `json:"created_at"`
}

// LengthStats 表示长度类统计。
type LengthStats struct {
	AvgMeasured float64 `json:"avg_measured"`
	MaxMeasured float64 `json:"max_measured"`
	MinMeasured float64 `json:"min_measured"`
	AvgMatched  float64 `json:"avg_matched"`
	AvgDistance float64 `json:"avg_distance"`
}

// Stats 汇总 connection-table 的各类统计。
type Stats struct {
	TotalConnections int              `json:"total_connections"`
	TotalDevices     int              `json:"total_devices"`
	TotalPorts       int              `json:"total_ports"`
	TotalCables      int              `json:"total_cables"`
	ConnectionTypes  map[string]int64 `json:"connection_types"`
	DeviceTypes      map[string]int64 `json:"device_types"`
	Cabinets         map[string]int64 `json:"cabinets"`
	PortStatus       map[string]int64 `json:"port_status"`
	LengthStats      LengthStats      `json:"length_stats"`
}
