package config

type NotificationConfig struct {
	Email   EmailConfig   `mapstructure:"email"`
	Webhook WebhookConfig `mapstructure:"webhook"`
	SMS     SMSConfig     `mapstructure:"sms"`
}

type EmailConfig struct {
	Enabled  bool     `mapstructure:"enabled"`
	SMTPHost string   `mapstructure:"smtp_host"`
	SMTPPort int      `mapstructure:"smtp_port"`
	Username string   `mapstructure:"username"`
	Password string   `mapstructure:"password"`
	From     string   `mapstructure:"from"`
	To       []string `mapstructure:"to"`
}

type WebhookConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	URL     string `mapstructure:"url"`
	Secret  string `mapstructure:"secret"`
}

type SMSConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	Provider   string   `mapstructure:"provider"`
	AccessKey  string   `mapstructure:"access_key"`
	SecretKey  string   `mapstructure:"secret_key"`
	SignName   string   `mapstructure:"sign_name"`
	TemplateID string   `mapstructure:"template_id"`
	Phones     []string `mapstructure:"phones"`
}

type SchedulerConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	BatchSize       int    `mapstructure:"batch_size"`
	ServerType      string `mapstructure:"server_type"`
	CheckConfigID   int    `mapstructure:"check_config_id"`
	MaxConcurrency  int    `mapstructure:"max_concurrency"`
	IntervalSeconds int    `mapstructure:"interval_seconds"`
	NotifyMinErrors int    `mapstructure:"notify_min_errors"`
}
