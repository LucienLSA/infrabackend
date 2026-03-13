package system

type Status struct {
	Status              string `json:"status"`
	Version             string `json:"version"`
	Timestamp           string `json:"timestamp"`
	WsBaseURL           string `json:"ws_base_url"`
	Goroutines          int    `json:"goroutines"`
	Alloc               uint64 `json:"alloc_bytes"`
	HeapAlloc           uint64 `json:"heap_alloc_bytes"`
	HeapInuse           uint64 `json:"heap_inuse_bytes"`
	StackInuse          uint64 `json:"stack_inuse_bytes"`
	NumGC               uint32 `json:"gc_count"`
	PauseTotalNs        uint64 `json:"gc_pause_total_ns"`
	GpuServersCount     int    `json:"gpu_servers_count"`
	CpuServersCount     int    `json:"cpu_servers_count"`
	StorageServersCount int    `json:"storage_servers_count"`
}

type MenuItem struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Icon     string     `json:"icon"`
	Children []MenuItem `json:"children,omitempty"`
}
