package envcheck

// Config 表示环境检查配置。
type Config struct {
	ID          int         `json:"id"`
	ConfigName  string      `json:"config_name"`
	ServerType  string      `json:"server_type"`
	Description string      `json:"description"`
	CheckItems  interface{} `json:"check_items"`
	IsActive    bool        `json:"is_active"`
	CreatedBy   string      `json:"created_by"`
	CreatedAt   string      `json:"created_at"`
	UpdatedAt   string      `json:"updated_at"`
}

// DefaultConfig 表示默认配置模板。
type DefaultConfig struct {
	ConfigName  string      `json:"config_name"`
	ServerType  string      `json:"server_type"`
	CheckItems  interface{} `json:"check_items"`
	Description string      `json:"description"`
}

// ConfigSummary 按服务器类型统计配置数量。
type ConfigSummary struct {
	TotalConfigs  int                            `json:"total_configs"`
	ActiveConfigs int                            `json:"active_configs"`
	ByServerType  map[string]ConfigSummaryByType `json:"by_server_type"`
}

// ConfigSummaryByType 描述单一类型的统计。
type ConfigSummaryByType struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Inactive int `json:"inactive"`
}
