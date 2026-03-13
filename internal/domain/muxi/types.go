package muxi

// Server 表示沐曦服务器。
type Server struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IP       string `json:"ip"`
	Status   string `json:"status"`
	GPUModel string `json:"gpu_model"`
	GPUCount int    `json:"gpu_count"`
	Memory   string `json:"memory"`
	Location string `json:"location"`
	LastSeen string `json:"last_seen"`
}

// Stats 汇总基础统计。
type Stats struct {
	Total   int `json:"total"`
	Online  int `json:"online"`
	Offline int `json:"offline"`
	Error   int `json:"error"`
}

// Detail 展示服务器详情。
type Detail struct {
	Server        Server         `json:"server"`
	GPUInfo       map[string]any `json:"gpu_info"`
	SystemMetrics map[string]any `json:"system_metrics"`
}
