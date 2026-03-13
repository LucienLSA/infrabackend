package dcgm

// TestRequest 表示启动 DCGM 测试的请求。
type TestRequest struct {
	TestType      string            `json:"test_type"`
	Duration      int               `json:"duration"`
	Servers       []string          `json:"servers"`
	ParallelTests bool              `json:"parallel_tests"`
	CustomParams  map[string]string `json:"custom_params"`
	JobID         string            `json:"job_id"`
	SkipUpload    bool              `json:"skip_upload"` // 是否跳过脚本下发
	RemoteDir     string            `json:"remote_dir"`  // 自定义远端目录（空用默认）
	ScriptPath    string            `json:"script_path"` // 自定义远端脚本路径
}

// TestResult 描述测试结果。
type TestResult struct {
	ServerIP string  `json:"server_ip"`
	Status   string  `json:"status"`
	Message  string  `json:"message"`
	Start    string  `json:"start_time"`
	End      string  `json:"end_time"`
	Duration float64 `json:"duration"`
	LogPath  string  `json:"log_path"`
	Logs     string  `json:"logs"`
}

// Test 描述一个 DCGM 测试。
type Test struct {
	TestID      string       `json:"test_id"`
	Request     TestRequest  `json:"request"`
	Status      string       `json:"status"`
	CreatedAt   string       `json:"created_at"`
	StartedAt   string       `json:"started_at"`
	CompletedAt string       `json:"completed_at"`
	Results     []TestResult `json:"results"`
	Message     string       `json:"message"`
}

// TestResponse 返回单个测试结果。
type TestResponse struct {
	Success           bool   `json:"success"`
	Message           string `json:"message"`
	TestID            string `json:"test_id"`
	EstimatedDuration int    `json:"estimated_duration"`
	Test              Test   `json:"test"`
}

// TestListResponse 返回分页列表。
type TestListResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Tests    []Test `json:"tests"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// StatusResponse 返回服务状态。
type StatusResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Status  map[string]any `json:"status"`
}

// TestType 描述测试类型。
type TestType struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
