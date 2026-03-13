package envcheck

// Server 表示环境检查服务器列表项。
type Server struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	IP            string `json:"ip"`
	Status        string `json:"status"`
	ServerType    string `json:"server_type"`
	Location      string `json:"location"`
	CPUModel      string `json:"cpu_model"`
	CPUCores      int    `json:"cpu_cores"`
	TotalMemoryGB int    `json:"total_memory_gb"`
	GPUCount      int    `json:"gpu_count"`
	GPUModel      string `json:"gpu_model"`
	OSName        string `json:"os_name"`
	LastCheck     string `json:"last_check_at"`
}

// Stats 表示环境检查统计。
type Stats struct {
	TotalServers   int `json:"total_servers"`
	CheckedServers int `json:"checked_servers"`
	PassedChecks   int `json:"passed_checks"`
	FailedChecks   int `json:"failed_checks"`
	RecentChecks   int `json:"recent_checks"`
}

// ExecutionResult 表示一次执行的结果。
type ExecutionResult struct {
	RecordID    int                    `json:"record_id"`
	ServerID    string                 `json:"server_id"`
	Status      string                 `json:"status"`
	Message     string                 `json:"message"`
	Details     map[string]any         `json:"details"`
	StartedAt   string                 `json:"started_at"`
	CompletedAt string                 `json:"completed_at"`
	DurationSec int                    `json:"duration_sec"`
	RawOutput   map[string]interface{} `json:"raw_output"`
}

// BatchExecutionResult 汇总批量执行情况。
type BatchExecutionResult struct {
	SuccessCount int               `json:"success_count"`
	FailCount    int               `json:"fail_count"`
	Results      []ExecutionResult `json:"results"`
}

// ExecutionSummary 表示最近一次检查摘要。
type ExecutionSummary struct {
	ServerID      string         `json:"server_id"`
	CheckID       int            `json:"check_id"`
	CheckType     string         `json:"check_type"`
	CaseName      string         `json:"case_name"`
	CaseResult    string         `json:"case_result"`
	ResultMessage map[string]any `json:"result_message"`
	Details       map[string]any `json:"details"`
	StartTime     string         `json:"start_time"`
	FinishTime    string         `json:"finish_time"`
}

// ApplyParseRequest 表示 apply-parse-result 请求体。
type ApplyParseRequest struct {
	FileType    string      `json:"fileType"`
	ParseResult ParseResult `json:"parseResult"`
}

// ParseResult 表示解析结果。
type ParseResult struct {
	ExcelData   []map[string]any `json:"excel_data"`
	Devices     []map[string]any `json:"devices"`
	Connections []map[string]any `json:"connections"`
	Errors      []any            `json:"errors"`
}

// ApplyParseSummary 表示导入结果。
type ApplyParseSummary struct {
	AddedRecords   int      `json:"addedRecords"`
	SkippedRecords int      `json:"skippedRecords"`
	TotalRecords   int      `json:"totalRecords"`
	Errors         []string `json:"errors"`
}

// Detail 表示服务器详情。
type Detail struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	IP          string             `json:"ip"`
	Status      string             `json:"status"`
	ServerType  string             `json:"server_type"`
	Location    string             `json:"location"`
	Hardware    map[string]any     `json:"hardware"`
	System      map[string]any     `json:"system"`
	Timestamps  map[string]string  `json:"timestamps"`
	LatestCheck *DetailLatestCheck `json:"latest_check"`
}

// DetailLatestCheck 表示详情中的最近检查记录。
type DetailLatestCheck struct {
	CheckStatus   string         `json:"check_status"`
	OverallResult string         `json:"overall_result"`
	CheckDetails  map[string]any `json:"check_details"`
	StartedAt     string         `json:"started_at"`
	CompletedAt   string         `json:"completed_at"`
	CheckDuration int            `json:"check_duration"`
}

// HistoryItem 表示检查历史记录。
type HistoryItem struct {
	ID            int    `json:"id"`
	ServerID      int    `json:"server_id"`
	ServerName    string `json:"server_name"`
	ServerIP      string `json:"server_ip"`
	CheckType     string `json:"check_type"`
	CheckStatus   string `json:"check_status"`
	OverallResult string `json:"overall_result"`
	CheckDuration int    `json:"check_duration"`
	StartedAt     string `json:"started_at"`
	CompletedAt   string `json:"completed_at"`
	ErrorMessage  string `json:"error_message"`
}

// Task 描述检查任务。
type Task struct {
	ID               int    `json:"id"`
	TaskName         string `json:"task_name"`
	TaskType         string `json:"task_type"`
	TargetType       string `json:"target_type"`
	TargetServers    []int  `json:"target_servers"`
	TargetSwitches   []int  `json:"target_switches"`
	CheckConfigID    int    `json:"check_config_id"`
	TaskStatus       string `json:"task_status"`
	Progress         int    `json:"progress"`
	TotalTargets     int    `json:"total_targets"`
	CompletedTargets int    `json:"completed_targets"`
	PassedTargets    int    `json:"passed_targets"`
	FailedTargets    int    `json:"failed_targets"`
	ErrorTargets     int    `json:"error_targets"`
	ScheduledAt      string `json:"scheduled_at"`
	StartedAt        string `json:"started_at"`
	CompletedAt      string `json:"completed_at"`
	CreatedAt        string `json:"created_at"`
	CreatedBy        string `json:"created_by"`
}

// TaskList 表示任务分页。
type TaskList struct {
	List     []Task `json:"list"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// TaskFilter 任务过滤条件。
type TaskFilter struct {
	Page     int
	PageSize int
	Status   string
	TaskType string
}

// Normalize 设置默认分页。
func (f *TaskFilter) Normalize() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 10
	}
}

// TaskCreateRequest 表示创建任务的入参。
type TaskCreateRequest struct {
	TaskName       string `json:"task_name"`
	TaskType       string `json:"task_type"`
	TargetType     string `json:"target_type"`
	TargetServers  []int  `json:"target_servers"`
	TargetSwitches []int  `json:"target_switches"`
	CheckConfigID  int    `json:"check_config_id"`
	ScheduledAt    string `json:"scheduled_at"`
}

// ExecutionStartRequest 表示批量执行检查的请求。
type ExecutionStartRequest struct {
	ServerIDs  []int    `json:"server_ids"`
	ConfigID   int      `json:"config_id"`
	CheckTypes []string `json:"check_types"`
}

// ExecutionStartResponse 返回执行结果。
type ExecutionStartResponse struct {
	Message     string `json:"message"`
	ServerCount int    `json:"server_count"`
	ConfigName  string `json:"config_name"`
}

// CheckResult 表示单条检查结果。
type CheckResult struct {
	ID            int            `json:"id"`
	ServerID      int            `json:"server_id"`
	ServerName    string         `json:"server_name"`
	ServerIP      string         `json:"server_ip"`
	CheckType     string         `json:"check_type"`
	CaseName      string         `json:"case_name"`
	CaseResult    string         `json:"case_result"`
	ResultCode    string         `json:"result_code"`
	ResultMessage map[string]any `json:"result_message"`
	StartTime     string         `json:"start_time"`
	FinishTime    string         `json:"finish_time"`
	DurationSec   int            `json:"duration_sec"`
}

// ServerSummary 汇总单台服务器状态。
type ServerSummary struct {
	ServerID   int    `json:"server_id"`
	ServerName string `json:"server_name"`
	ServerIP   string `json:"server_ip"`
	Status     string `json:"status"`
	LastCheck  string `json:"last_check"`
}

// BatchSummary 表示批量汇总。
type BatchSummary struct {
	TotalServers int             `json:"total_servers"`
	Passed       int             `json:"passed"`
	Failed       int             `json:"failed"`
	Error        int             `json:"error"`
	Summaries    []ServerSummary `json:"summaries"`
}

// UploadHistoryItem 描述上传记录。
type UploadHistoryItem struct {
	ID        int            `json:"id"`
	FileName  string         `json:"file_name"`
	FileType  string         `json:"file_type"`
	Status    string         `json:"status"`
	Summary   map[string]any `json:"summary"`
	CreatedAt string         `json:"created_at"`
}

// UploadHistoryResponse 分页返回上传记录。
type UploadHistoryResponse struct {
    List     []UploadHistoryItem `json:"list"`
    Total    int                 `json:"total"`
    Page     int                 `json:"page"`
    PageSize int                 `json:"page_size"`
}

type AlertItem struct {
    ServerID          int               `json:"server_id"`
    ServerName        string            `json:"server_name"`
    ServerIP          string            `json:"server_ip"`
    ServerType        string            `json:"server_type"`
    Status            string            `json:"status"`
    LastResult        string            `json:"last_result"`
    LastStartedAt     string            `json:"last_started_at"`
    LastCompletedAt   string            `json:"last_completed_at"`
    ConsecutiveErrors int               `json:"consecutive_errors"`
    ErrorMessage      string            `json:"error_message"`
    Details           map[string]any    `json:"details"`
}

type AlertList struct {
    Items    []AlertItem `json:"items"`
    Total    int         `json:"total"`
    Page     int         `json:"page"`
    PageSize int         `json:"page_size"`
}

type AlertFilter struct {
    Page           int
    PageSize       int
    ServerType     string
    Since          string
    MinConsecutive int
}
