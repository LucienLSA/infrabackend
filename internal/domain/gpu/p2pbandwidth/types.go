package p2pbandwidth

type Task struct {
	ID          string `json:"id"`
	IP          string `json:"ip"`
	Status      string `json:"status"`
	LogPath     string `json:"log_path"`
	StartedAt   string `json:"started_at"`
	CompletedAt string `json:"completed_at"`
	Error       string `json:"error"`
}

type Stats struct {
	Total     int `json:"total"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
}

// StartRequest 允许自定义脚本处理方式。
type StartRequest struct {
	IP         string `json:"ip"`
	SkipUpload bool   `json:"skip_upload"` // 是否跳过下发脚本/工具
	RemoteDir  string `json:"remote_dir"`  // 远端工作目录，空则用默认
	ScriptPath string `json:"script_path"` // 远端脚本绝对路径（跳过下发时可指定）
	BinaryPath string `json:"binary_path"` // 远端工具绝对路径（跳过下发时可指定）
}
