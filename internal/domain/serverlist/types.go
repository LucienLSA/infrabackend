package serverlist

// Server 表示统一服务器列表中的一条记录。
type Server struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IP        string `json:"ip"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	CPU       string `json:"cpu"`
	Memory    string `json:"memory"`
	GPU       string `json:"gpu"`
	Storage   string `json:"storage"`
	OS        string `json:"os"`
	Location  string `json:"location"`
	LastCheck string `json:"lastCheck"`
}

// ListResult 汇总列表数据与统计。
type ListResult struct {
	Servers      []Server `json:"servers"`
	Total        int      `json:"total"`
	GPUCount     int      `json:"gpu_count"`
	CPUCount     int      `json:"cpu_count"`
	StorageCount int      `json:"storage_count"`
}

// StatsResult 表示统计接口返回值。
type StatsResult struct {
	TotalServers   int `json:"total_servers"`
	GPUServers     int `json:"gpu_servers"`
	CPUServers     int `json:"cpu_servers"`
	StorageServers int `json:"storage_servers"`
	OnlineServers  int `json:"online_servers"`
	OfflineServers int `json:"offline_servers"`
}
