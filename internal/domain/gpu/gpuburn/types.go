package gpuburn

// Config 描述 GPU Burn 测试配置。
type Config struct {
	Duration         int      `json:"duration"`
	MemoryUsage      float64  `json:"memory_usage"`
	MatrixSize       int      `json:"matrix_size"`
	Servers          []string `json:"servers"`
	ParallelTests    bool     `json:"parallel_tests"`
	UseDoubles       bool     `json:"use_doubles"`
	UseTensorCores   bool     `json:"use_tensor_cores"`
	GPUIndex         *int     `json:"gpu_index"`
	CompareKernel    string   `json:"compare_kernel"`
	TimeoutThreshold int      `json:"timeout_threshold"`
	SkipUpload       bool     `json:"skip_upload"` // 是否跳过下发，直接使用远端已有二进制
	RemoteDir        string   `json:"remote_dir"`  // 自定义远端目录（默认 /tmp/aidoc/gpu_burn）
	BinaryPath       string   `json:"binary_path"` // 远端二进制绝对路径（不传则按目录默认）
}

// Result 描述单个 GPU 的测试结果。
type Result struct {
	ServerIP    string  `json:"server_ip"`
	GPUID       int     `json:"gpu_id"`
	TestID      string  `json:"test_id"`
	Status      string  `json:"status"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Duration    float64 `json:"duration"`
	GFLOPS      float64 `json:"gflops"`
	MemoryUsed  float64 `json:"memory_used"`
	Temperature float64 `json:"temperature"`
	PowerUsage  float64 `json:"power_usage"`
	Error       string  `json:"error_message"`
	RawOutput   string  `json:"raw_output"`
}

// Test 描述一个 GPU Burn 任务。
type Test struct {
	TestID            string   `json:"test_id"`
	Config            Config   `json:"config"`
	Status            string   `json:"status"`
	CreatedAt         string   `json:"created_at"`
	StartedAt         string   `json:"started_at"`
	CompletedAt       string   `json:"completed_at"`
	Results           []Result `json:"results"`
	TotalServers      int      `json:"total_servers"`
	SuccessfulServers int      `json:"successful_servers"`
	FailedServers     int      `json:"failed_servers"`
	Message           string   `json:"message"`
}

// Response 描述启动测试的响应。
type Response struct {
	TestID            string `json:"test_id"`
	Status            string `json:"status"`
	Message           string `json:"message"`
	EstimatedDuration int    `json:"estimated_duration"`
}

// ServerStatus 返回服务器在线状态与简单 GPU 信息。
type ServerStatus struct {
	IP       string        `json:"ip"`
	Status   string        `json:"status"`
	GPUCount int           `json:"gpu_count"`
	GPUInfo  []interface{} `json:"gpu_info"`
	Message  string        `json:"message"`
}

// Health 描述健康检查输出。
type Health struct {
	Status      string `json:"status"`
	ActiveTests int    `json:"active_tests"`
}
