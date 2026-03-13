package config

import "time"

type HTTPConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"readTimeout"`
	WriteTimeout time.Duration `mapstructure:"writeTimeout"`
	IdleTimeout  time.Duration `mapstructure:"idleTimeout"`
	CORS         CORSConfig    `mapstructure:"cors"`
}

type CORSConfig struct {
	AllowedOrigins   []string      `mapstructure:"allowedOrigins"`
	AllowedMethods   []string      `mapstructure:"allowedMethods"`
	AllowedHeaders   []string      `mapstructure:"allowedHeaders"`
	ExposedHeaders   []string      `mapstructure:"exposedHeaders"`
	AllowCredentials bool          `mapstructure:"allowCredentials"`
	MaxAge           time.Duration `mapstructure:"maxAge"`
}
