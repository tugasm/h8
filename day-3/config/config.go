package config

type Config struct {
	AppEnvMode AppEnvMode `mapstructure:"appEnvMode"`
	Cors       Cors       `mapstructure:"cors"`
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
