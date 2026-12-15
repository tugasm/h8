package config

import "time"

type Config struct {
	AppEnvMode AppEnvMode `mapstructure:"appEnvMode"`
	Cors       Cors       `mapstructure:"cors"`
	Database   Database   `mapstructure:"database"`
}

type AppEnvMode struct {
	Mode        string `mapstructure:"mode"`
	Port        string `mapstructure:"port"`
	ServiceName string `mapstructure:"serviceName"`
	LogLevel    string `mapstructure:"logLevel"`
}

type Cors struct {
	AllowOrigins []string `mapstructure:"allowOrigins"`
}

type Database struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"sslmMde"`
	MaxConns        int32         `mapstructure:"maxConns"`
	ConnMaxIdleTime time.Duration `mapstructure:"connMaxIdleTime"`
	ConnTimeout     time.Duration `mapstructure:"connTimeout"`
}
