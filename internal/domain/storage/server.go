package storage

// Server 表示存储服务器列表项。
type Server struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	IP            string `json:"ip"`
	Status        string `json:"status"`
	StorageType   string `json:"storageType"`
	TotalCapacity string `json:"totalCapacity"`
	UsedCapacity  string `json:"usedCapacity"`
	Available     string `json:"availableCapacity"`
	Location      string `json:"location"`
	LastSeen      string `json:"lastSeen"`
	OS            string `json:"os"`
	CPUModel      string `json:"cpuModel"`
	CPUCores      int    `json:"cpuCores"`
	TotalMemory   string `json:"totalMemory"`
	CPUUsage      string `json:"cpuUsage"`
	MemoryUsage   string `json:"memoryUsage"`
	Temperature   string `json:"temperature"`
	IOPS          string `json:"iops"`
	Throughput    string `json:"throughput"`
	Latency       string `json:"latency"`
	PowerStatus   string `json:"powerStatus"`
	DeviceRole    string `json:"deviceRole"`
	Hostname      string `json:"hostname"`
	Rack          string `json:"rack"`
	UPosition     any    `json:"uPosition"`
	OSVersion     string `json:"osVersion"`
	ManagementIP  string `json:"managementIP"`
	BusinessIP    string `json:"businessIP"`
}

// Stats 表示统计数据。
type Stats struct {
	Total   int `json:"total"`
	Online  int `json:"online"`
	Offline int `json:"offline"`
	Error   int `json:"error"`
}
