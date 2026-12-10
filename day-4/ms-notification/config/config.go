package config

import "time"

type Config struct {
	AppEnvMode AppEnvMode `mapstructure:"appEnvMode"`
	LoanEvents LoanEvents `mapstructure:"loanEvents"`
	Sender     Sender     `mapstructure:"sender"`
}

type AppEnvMode struct {
	Mode        string `mapstructure:"mode"`
	Port        string `mapstructure:"port"`
	ServiceName string `mapstructure:"serviceName"`
	LogLevel    string `mapstructure:"logLevel"`
}

// LoanEvents : alamat stream SSE milik ms-sentosa-loanapp.
type LoanEvents struct {
	URL            string        `mapstructure:"url"`
	ReconnectDelay time.Duration `mapstructure:"reconnectDelay"`
}

type Sender struct {
	Delay time.Duration `mapstructure:"delay"` // simulasi gateway WhatsApp yang lambat
}
