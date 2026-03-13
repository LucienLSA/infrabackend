package softwareinstall

// InstallRequest 表示软件安装请求。
type InstallRequest struct {
	Servers         []string       `json:"servers"`
	SoftwareType    string         `json:"softwareType"`
	InstallMethod   string         `json:"installMethod"`
	ParallelInstall bool           `json:"parallelInstall"`
	Timeout         int            `json:"timeout"`
	RetryCount      int            `json:"retryCount"`
	CustomScript    string         `json:"customScript"`
	PackageManager  string         `json:"packageManager"`
	UpdateSystem    bool           `json:"updateSystem"`
	InstallDeps     bool           `json:"installDependencies"`
	SoftwareList    []SoftwareItem `json:"softwareList"`
}

// SoftwareItem 描述单个软件。
type SoftwareItem struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	InstallMethod string `json:"installMethod"`
	Selected      bool   `json:"selected"`
}

// TaskResult 描述某台服务器执行状态。
type TaskResult struct {
	ServerIP string  `json:"server_ip"`
	Status   string  `json:"status"`
	Message  string  `json:"message"`
	Start    string  `json:"start_time"`
	End      string  `json:"end_time"`
	Duration float64 `json:"duration"`
}

// Task 描述安装任务。
type Task struct {
	TaskID       string         `json:"task_id"`
	Status       string         `json:"status"`
	CreatedAt    string         `json:"created_at"`
	StartedAt    string         `json:"started_at"`
	CompletedAt  string         `json:"completed_at"`
	SuccessCount int            `json:"success_count"`
	FailedCount  int            `json:"failed_count"`
	Results      []TaskResult   `json:"results"`
	Config       InstallRequest `json:"install_config"`
}

// TemplateMap 返回模板分类。
type TemplateMap struct {
	Templates map[string][]TemplateItem `json:"templates"`
}

// TemplateItem 描述模板条目。
type TemplateItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
}
