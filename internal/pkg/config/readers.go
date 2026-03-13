package config

import (
	"github.com/spf13/viper"
)

func ReadApp(v *viper.Viper) (AppConfig, error) {
	var c AppConfig
	err := v.UnmarshalKey("app", &c)
	return c, err
}

func ReadHTTP(v *viper.Viper) (HTTPConfig, error) {
	var c HTTPConfig
	err := v.UnmarshalKey("http", &c)
	return c, err
}

func ReadLog(v *viper.Viper) (LogConfig, error) {
	var c LogConfig
	err := v.UnmarshalKey("log", &c)
	return c, err
}

func ReadDatabase(v *viper.Viper) (DatabaseConfig, error) {
	var c DatabaseConfig
	err := v.UnmarshalKey("database", &c)
	return c, err
}

func ReadVenusDatabase(v *viper.Viper) (DatabaseConfig, error) {
	var c DatabaseConfig
	err := v.UnmarshalKey("venusDatabase", &c)
	return c, err
}

func ReadAuth(v *viper.Viper) (AuthConfig, error) {
	var c AuthConfig
	err := v.UnmarshalKey("auth", &c)
	return c, err
}

func ReadSSH(v *viper.Viper) (SSHConfig, error) {
	var c SSHConfig
	err := v.UnmarshalKey("ssh", &c)
	return c, err
}

func ReadUser(v *viper.Viper) (UserConfig, error) {
    var c UserConfig
    err := v.UnmarshalKey("user", &c)
    return c, err
}

func ReadNotifications(v *viper.Viper) (NotificationConfig, error) {
    var c NotificationConfig
    err := v.UnmarshalKey("notifications", &c)
    return c, err
}

func ReadScheduler(v *viper.Viper) (SchedulerConfig, error) {
    var c SchedulerConfig
    err := v.UnmarshalKey("scheduler", &c)
    return c, err
}
