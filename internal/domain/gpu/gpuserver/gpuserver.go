package gpuserver

// Server 描述 GPU 服务器返回数据。
type Server struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	IP          string `json:"ip"`
	Status      string `json:"status"`
	GPUCount    int    `json:"gpuCount"`
	GPUModel    string `json:"gpuModel"`
	Memory      string `json:"memory"`
	CPUInfo     string `json:"cpuInfo"`
	Location    string `json:"location"`
	LastSeen    string `json:"lastSeen"`
	SSHUsername string `json:"sshUsername"`
	SSHPassword string `json:"sshPassword"`
	SSHPort     int    `json:"sshPort"`
	GPUType     string `json:"gpuType"`
	
	// Out-of-band management fields
	OobIP       string `json:"oobIp"`
	OobUsername string `json:"oobUsername"`
	OobPassword string `json:"oobPassword"`
}
