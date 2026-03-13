package gpuserver

type Stats struct {
	Total       int `json:"total"`
	Online      int `json:"online"`
	Offline     int `json:"offline"`
	Error       int `json:"error"`
	Maintenance int `json:"maintenance"`
	TotalGpus   int `json:"totalGpus"`
}

type Details struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	IP             string `json:"ip"`
	BusinessIP     string `json:"businessIp"`
	ManagementIP   string `json:"managementIp"`
	GPUCount       int    `json:"gpuCount"`
	GPUModel       string `json:"gpuModel"`
	Memory         string `json:"memory"`
	CPUInfo        string `json:"cpuInfo"`
	Location       string `json:"location"`
	OS             string `json:"os"`
	Kernel         string `json:"kernel"`
	TotalMemory    string `json:"totalMemory"`
	CPUCores       int    `json:"cpuCores"`
	Status         string `json:"status"`
	LastSeen       string `json:"lastSeen"`
	ServerType     string `json:"serverType"`
	DeviceRole     string `json:"deviceRole"`
	Hostname       string `json:"hostname"`
	DeviceName     string `json:"deviceName"`
	Rack           string `json:"rack"`
	UPosition      any    `json:"uPosition"`
	OSVersion      string `json:"osVersion"`
	LoginMethod    string `json:"loginMethod"`
	GPUUsage       string `json:"gpuUsage"`
	MemoryUsage    string `json:"memoryUsage"`
	Temperature    string `json:"temperature"`
	PowerUsage     string `json:"powerUsage"`
	FanSpeed       string `json:"fanSpeed"`
	Uptime         string `json:"uptime"`
	ProcessesCount int    `json:"processesCount"`
	DriverVersion  string `json:"driverVersion"`
	CUDAVersion    string `json:"cudaVersion"`
	
	// Out-of-band management fields
	OobIP       string `json:"oobIp"`
	OobUsername string `json:"oobUsername"`
	OobPassword string `json:"oobPassword"`
}
