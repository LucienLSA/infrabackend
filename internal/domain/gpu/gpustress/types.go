package gpustress

// TestTypeInfo 描述可用测试类型。
type TestTypeInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// GPUBurnConfig 子配置。
type GPUBurnConfig struct {
	Duration    int     `json:"duration"`
	MemoryUsage float64 `json:"memory_usage"`
}

// FLDConfig 子配置。
type FLDConfig struct {
	Duration int `json:"duration"`
}

// P2PConfig 子配置。
type P2PConfig struct {
	Duration int `json:"duration"`
}

// Request 启动 GPU 压测请求。
type Request struct {
	TestType      string         `json:"test_type"`
	Servers       []string       `json:"servers"`
	GPUBurnConfig *GPUBurnConfig `json:"gpu_burn_config"`
	FLDConfig     *FLDConfig     `json:"fld_config"`
	P2PConfig     *P2PConfig     `json:"p2p_config"`
	SkipUpload    bool           `json:"skip_upload"` // 是否跳过脚本下发，直接使用远端已有文件
	RemoteDir     string         `json:"remote_dir"`  // 自定义远端工作目录（留空使用默认）
	ScriptPath    string         `json:"script_path"` // 自定义脚本绝对路径（跳过下发时使用，留空按目录默认）
	BinaryPath    string         `json:"binary_path"` // 自定义二进制绝对路径（跳过下发时使用，留空按目录默认）
}

// Result 描述某台服务器的测试结果。
type Result struct {
	ServerIP string `json:"server_ip"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	LogPath  string `json:"log_path"`
	Logs     string `json:"logs"`
}

// Test 描述测试详情。
type Test struct {
	TestID       string   `json:"test_id"`
	TestType     string   `json:"test_type"`
	Servers      []string `json:"servers"`
	Status       string   `json:"status"`
	CreatedAt    string   `json:"created_at"`
	StartedAt    string   `json:"started_at"`
	CompletedAt  string   `json:"completed_at"`
	Results      []Result `json:"results"`
	Message      string   `json:"message"`
	DurationSecs int      `json:"duration_secs"`
}

// ListResponse 返回测试列表。
type ListResponse struct {
	Tests    []Test `json:"tests"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// Response 启动测试响应。
type Response struct {
	Success           bool   `json:"success"`
	Message           string `json:"message"`
	TestID            string `json:"test_id"`
	EstimatedDuration int    `json:"estimated_duration"`
	Test              Test   `json:"test"`
}

// StatusResponse 描述服务状态。
type StatusResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Status  map[string]any `json:"status"`
}

// ServerItem 描述可用服务器。
type ServerItem struct {
	IP         string        `json:"ip"`
	Hostname   string        `json:"hostname"`
	Status     string        `json:"status"`
	GPUCount   int           `json:"gpu_count"`
	GPUInfo    []interface{} `json:"gpu_info"`
	Location   string        `json:"location"`
	LastUpdate string        `json:"last_update"`
}
