package celery

// CallTaskRequest represents the request to call a Celery task
type CallTaskRequest struct {
	TaskName string        `json:"task_name" binding:"required"`
	Args     []interface{} `json:"args" binding:"required"`
	Kwargs   interface{}   `json:"kwargs,omitempty"`
	Timeout  int           `json:"timeout,omitempty"` // Timeout in seconds
}

// CallTaskResponse represents the response from a Celery task call
type CallTaskResponse struct {
	TaskID string      `json:"task_id"`
	Status string      `json:"status"`
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// GetTaskStatusRequest represents the request to get task status
type GetTaskStatusRequest struct {
	TaskID string `json:"task_id" binding:"required"`
}

// GetTaskStatusResponse represents the response from getting task status
type GetTaskStatusResponse struct {
	TaskID string      `json:"task_id"`
	Status string      `json:"status"`
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// RevokeTaskRequest represents the request to revoke a task
type RevokeTaskRequest struct {
	TaskID string `json:"task_id" binding:"required"`
}

// RevokeTaskResponse represents the response from revoking a task
type RevokeTaskResponse struct {
	TaskID  string `json:"task_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// CeleryActionResponse represents the response for Celery actions like start/stop worker
type CeleryActionResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	PID     int    `json:"pid,omitempty"`
	Error   string `json:"error,omitempty"`
}

// SSH Task Specific Types

// SSHCredential represents SSH connection credentials
type SSHCredential struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// SSHRequest represents the request to execute SSH commands
type SSHRequest struct {
	ProxyHost     string          `json:"proxy_host" binding:"required"`
	ProxyPort     int             `json:"proxy_port" binding:"required"`
	ProxyUser     string          `json:"proxy_user" binding:"required"`
	ProxyPassword string          `json:"proxy_password" binding:"required"`
	Targets       []SSHCredential `json:"targets" binding:"required"`
	Commands      []string        `json:"commands" binding:"required"`
	Timeout       int             `json:"timeout,omitempty"`
	Concurrency   int             `json:"concurrency,omitempty"`
}

// SSHResponse represents the response from SSH execution
type SSHResponse struct {
	TaskID  string      `json:"task_id"`
	Status  string      `json:"status"`
	Results interface{} `json:"results,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// UploadFileRequest represents the request to upload files via SSH
type UploadFileRequest struct {
	ProxyHost     string          `json:"proxy_host" binding:"required"`
	ProxyPort     int             `json:"proxy_port" binding:"required"`
	ProxyUser     string          `json:"proxy_user" binding:"required"`
	ProxyPassword string          `json:"proxy_password" binding:"required"`
	Targets       []SSHCredential `json:"targets" binding:"required"`
	LocalPath     string          `json:"local_path" binding:"required"`
	RemotePath    string          `json:"remote_path" binding:"required"`
	Timeout       int             `json:"timeout,omitempty"`
	Concurrency   int             `json:"concurrency,omitempty"`
}

// UploadFileResponse represents the response from file upload
type UploadFileResponse struct {
	TaskID  string      `json:"task_id"`
	Status  string      `json:"status"`
	Results interface{} `json:"results,omitempty"`
	Error   string      `json:"error,omitempty"`
}
