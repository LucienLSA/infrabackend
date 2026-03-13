package config

import "time"

type SSHConfig struct {
	Hostname        string        `mapstructure:"hostname"`
	Port            int           `mapstructure:"port"`
	Username        string        `mapstructure:"username"`
	Password        string        `mapstructure:"password"`
	PrivateKey      string        `mapstructure:"private_key"`
	Passphrase      string        `mapstructure:"passphrase"`
	Timeout         time.Duration `mapstructure:"timeout"`
	Hosts           []SSHHost     `mapstructure:"hosts"`
	NotifyMinErrors int           `mapstructure:"notify_min_errors"`
}

type SSHHost struct {
	IP         string `mapstructure:"ip"`
	Port       int    `mapstructure:"port"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	PrivateKey string `mapstructure:"private_key"`
	Passphrase string `mapstructure:"passphrase"`
}

func (s SSHConfig) WithHost(host string) SSHConfig {
	s.Hostname = host
	return s
}

func (s SSHConfig) EffectivePort() int {
	if s.Port == 0 {
		return 22
	}
	return s.Port
}

func (s SSHConfig) TimeoutDuration() time.Duration {
	if s.Timeout == 0 {
		return 10 * time.Second
	}
	return s.Timeout
}

func (s SSHConfig) Resolve(ip string) SSHConfig {
	for _, host := range s.Hosts {
		if host.Match(ip) {
			cfg := s
			if host.Port > 0 {
				cfg.Port = host.Port
			}
			if host.Username != "" {
				cfg.Username = host.Username
			}
			if host.Password != "" {
				cfg.Password = host.Password
			}
			if host.PrivateKey != "" {
				cfg.PrivateKey = host.PrivateKey
			}
			if host.Passphrase != "" {
				cfg.Passphrase = host.Passphrase
			}
			cfg.Hostname = ip
			return cfg
		}
	}
	return s.WithHost(ip)
}

func (h SSHHost) Match(target string) bool {
	return target == h.IP
}
