package tasks

type Target struct {
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type Proxy struct {
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type Step struct {
	Name       string            `json:"name"`
	CD         string            `json:"cd"`
	Run        string            `json:"run"`
	Template   string            `json:"template"`
	UploadPath string            `json:"upload_path"`
	UploadData string            `json:"upload_data"`
	Sudo       bool              `json:"sudo"`
	TimeoutSec int               `json:"timeout"`
	DependsOn  []string          `json:"depends_on"`
	Env        map[string]string `json:"env"`
	OnError    string            `json:"on_error"`
}

type Options struct {
	Parallel         bool              `json:"parallel"`
	TimeoutSec       int               `json:"timeout"`
	Retry            int               `json:"retry"`
	RetryIntervalSec int               `json:"retry_interval"`
	Env              map[string]string `json:"env"`
	Wait             bool              `json:"wait"`
	WaitTimeoutSec   int               `json:"wait_timeout"`
}

type GenericTaskRequest struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	StartedBy string   `json:"started_by"`
	Targets   []Target `json:"targets"`
	Options   Options  `json:"options"`
	Proxy     *Proxy   `json:"proxy"`
	Steps     []Step   `json:"steps"`
}

func (r *GenericTaskRequest) Valid() bool {
	if len(r.Targets) == 0 {
		return false
	}
	for _, t := range r.Targets {
		if t.IP == "" {
			return false
		}
	}
	if len(r.Steps) == 0 {
		return false
	}
	return true
}
