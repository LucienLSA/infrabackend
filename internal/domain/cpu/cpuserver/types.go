package cpuserver

// Server 表示 CPU 服务器列表项。
type Server struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IP       string `json:"ip"`
	Status   string `json:"status"`
	CPUModel string `json:"cpuModel"`
	CPUCores int    `json:"cpuCores"`
	Memory   string `json:"memory"`
	Location string `json:"location"`
	LastSeen string `json:"lastSeen"`
}

// Stats 表示统计信息。
type Stats struct {
	Total       int `json:"total"`
	Online      int `json:"online"`
	Offline     int `json:"offline"`
	Error       int `json:"error"`
	Maintenance int `json:"maintenance"`
	TotalCores  int `json:"totalCores"`
}

// Details 表示 CPU 服务器详情。
type Details struct {
	Server
	OS             string      `json:"os"`
	Kernel         string      `json:"kernel"`
	TotalMemory    string      `json:"totalMemory"`
	DiskCount      int         `json:"diskCount"`
	CPUUsage       string      `json:"cpuUsage"`
	MemoryUsage    string      `json:"memoryUsage"`
	DiskUsage      string      `json:"diskUsage"`
	LoadAverage    string      `json:"loadAverage"`
	Uptime         string      `json:"uptime"`
	NetworkInfo    string      `json:"networkInfo"`
	ProcessesCount int         `json:"processesCount"`
	Temperature    string      `json:"temperature"`
	PowerStatus    string      `json:"powerStatus"`
	ServicesStatus interface{} `json:"servicesStatus"`
	Description    string      `json:"description"`
}
