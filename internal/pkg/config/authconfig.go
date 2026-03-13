package config

import "time"

type AuthConfig struct {
	TokenTTL  time.Duration     `mapstructure:"tokenTTL"`
	RefreshTTL time.Duration    `mapstructure:"refreshTTL"`
	Sessions   AuthSessionsCfg  `mapstructure:"sessions"`
	Revocation AuthRevocationCfg `mapstructure:"revocation"`
	Security   AuthSecurityCfg  `mapstructure:"security"`
	Users     []AuthUser        `mapstructure:"users"`
	Secret    string            `mapstructure:"secret"`
	Issuer    string            `mapstructure:"issuer"`
	SeedAdmin AuthSeedAdmin     `mapstructure:"seedAdmin"`
	Policy    []AuthPolicyRule  `mapstructure:"policy"`
	Public    []AuthPublicRoute `mapstructure:"public"`
}

type AuthUser struct {
	Username string   `mapstructure:"username"`
	Password string   `mapstructure:"password"`
	Nickname string   `mapstructure:"nickname"`
	Roles    []string `mapstructure:"roles"`
}

type AuthSeedAdmin struct {
	Enabled  bool   `mapstructure:"enabled"`
	Password string `mapstructure:"password"`
	Nickname string `mapstructure:"nickname"`
}

type AuthPolicyRule struct {
	Method        string   `mapstructure:"method"`
	Path          string   `mapstructure:"path"`
	RequiredRoles []string `mapstructure:"requiredRoles"`
}

type AuthPublicRoute struct {
	Method string `mapstructure:"method"`
	Path   string `mapstructure:"path"`
}

type AuthSessionsCfg struct {
	MaxPerUser int `mapstructure:"maxPerUser"`
}

type AuthRevocationCfg struct {
	Enabled bool   `mapstructure:"enabled"`
	Backend string `mapstructure:"backend"`
}

type AuthSecurityCfg struct {
	RefreshPepper string `mapstructure:"refreshPepper"`
}
