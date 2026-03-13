package batchinstall

// InstallConfig 描述 PXE 装机配置。
type InstallConfig struct {
	Hostname         string   `json:"hostname"`
	Username         string   `json:"username"`
	Password         string   `json:"password"`
	NetworkInterface string   `json:"network_interface"`
	BootMode         string   `json:"boot_mode"`
	DiskPath         string   `json:"disk_path"`
	Packages         []string `json:"packages"`
	Timezone         string   `json:"timezone"`
	KeyboardLayout   string   `json:"keyboard_layout"`
}

// BatchInstallRequest 描述批量装机请求。
type BatchInstallRequest struct {
	TargetIPs           []string      `json:"target_ips"`
	Config              InstallConfig `json:"config"`
	ISOPath             string        `json:"iso_path"`
	AutoinstallTemplate string        `json:"autoinstall_template"`
}

// InstallStatus 表示单台机器的进度。
type InstallStatus struct {
	IP        string   `json:"ip"`
	Status    string   `json:"status"`
	Progress  int      `json:"progress"`
	Message   string   `json:"message"`
	StartTime string   `json:"start_time"`
	EndTime   string   `json:"end_time"`
	Logs      []string `json:"logs"`
}

// BatchInstallResponse 汇总任务状态。
type BatchInstallResponse struct {
	TaskID        string          `json:"task_id"`
	Status        string          `json:"status"`
	TotalTargets  int             `json:"total_targets"`
	Completed     int             `json:"completed"`
	Failed        int             `json:"failed"`
	Targets       []InstallStatus `json:"targets"`
	CreatedAt     string          `json:"created_at"`
	LastUpdatedAt string          `json:"last_updated_at"`
}

// TemplateInfo 描述自动安装模板。
type TemplateInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
}

// TemplateResponse 返回模板列表。
type TemplateResponse struct {
	Templates        []TemplateInfo `json:"templates"`
	DefaultTemplates []TemplateInfo `json:"default_templates"`
}

// ServiceState 描述 PXE 服务状态。
type ServiceState struct {
	Status  string `json:"status"`
	Enabled bool   `json:"enabled"`
}

// ServicesStatus 返回 dnsmasq/apache/tftp 状态。
type ServicesStatus struct {
	DNSMasq ServiceState `json:"dnsmasq"`
	Apache  ServiceState `json:"apache2"`
	TFTP    ServiceState `json:"tftp"`
}

// ISOItem 描述 ISO 镜像。
type ISOItem struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Size   int64   `json:"size"`
	SizeMB float64 `json:"size_mb"`
}

// ISOList 返回镜像列表。
type ISOList struct {
	ISOs []ISOItem `json:"isos"`
}

// RedfishBootRequest 描述 Redfish 启动请求。
type RedfishBootRequest struct {
	ServerIP  string `json:"server_ip" binding:"required"`
	BootNext  string `json:"boot_next" binding:"required"`
	AuthUser  string `json:"auth_user" binding:"required"`
	AuthPass  string `json:"auth_pass" binding:"required"`
	ResetType string `json:"reset_type"`
	// 新增厂商选择字段
	Manufacturer string `json:"manufacturer" binding:"required"`
}

// RedfishBootResponse 描述 Redfish 启动配置响应。
type RedfishBootResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Logs    string `json:"logs"`
	Steps   []struct {
		Action  string `json:"action"`
		Success bool   `json:"success"`
		Message string `json:"message"`
	} `json:"steps"`
}

// PXEDeployRequest 描述 PXE 部署请求。
type PXEDeployRequest struct {
	OSType         string `json:"ostype" binding:"required"`        // 操作系统类型
	OSVersion      string `json:"os_version" binding:"required"`    // 操作系统版本，支持 ubuntu22.04、centos7.9、centos8.5
	ServerIP       string `json:"server_ip" binding:"required"`     // 服务器IP
	PXEInterface   string `json:"pxe_interface" binding:"required"` // PXE网卡接口
	Hostname       string `json:"hostname" binding:"required"`      // 主机名
	Username       string `json:"username" binding:"required"`      // 用户名
	NtpServerIP    string `json:"ntp_server_ip" binding:"required"` // NTP服务器IP
	Password       string `json:"password" binding:"required"`      // 密码
	Timezone       string `json:"timezone"`                         // 时区
	InstallSource  string `json:"install_source"`                   // 安装源
	InstallDrivers bool   `json:"install_drivers"`                  // 是否安装驱动
	KernelPackage  string `json:"kernel_package"`                   // 内核包
	// 目录路径参数
	TFTPBootDir string `json:"tftpboot_dir" binding:"required"` // TFTP目录路径
	WWWDIR      string `json:"www_dir" binding:"required"`      // HTTP根目录路径
	DNSMASQConf string `json:"dnsmasq_conf" binding:"required"` // dnsmasq配置文件路径
}

// PXEDeployResponse 描述 PXE 部署响应。
type PXEDeployResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Logs    string `json:"logs"`
	Summary struct {
		ServerIP       string `json:"server_ip"`
		PXERange       string `json:"pxe_range"`
		ISOAccessURL   string `json:"iso_access_url"`
		AutoinstallURL string `json:"autoinstall_url"`
		DefaultAccount string `json:"default_account"`
		BackupFiles    string `json:"backup_files"`
	} `json:"summary"`
}
