package config

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	AppEnvMode    AppEnvMode    `mapstructure:"appEnvMode"`
	Cors          Cors          `mapstructure:"cors"`
	PolicyService PolicyService `mapstructure:"policyService"`
	Database      Database      `mapstructure:"database"`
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

// PolicyService : alamat ms-policy, dipakai untuk validasi polis saat pengajuan pinjaman.
type PolicyService struct {
	BaseURL string        `mapstructure:"baseUrl"`
	Timeout time.Duration `mapstructure:"timeout"`
}

type Database struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"sslMode"`
	MaxConns        int32         `mapstructure:"maxConns"`
	ConnMaxIdleTime time.Duration `mapstructure:"connMaxIdleTime"`
	ConnTimeout     time.Duration `mapstructure:"connTimeout"`
}

// Validate dipanggil saat startup agar aplikasi gagal cepat bila konfigurasi salah.
func (c *Config) Validate() error {
	var errs []error
	if c.AppEnvMode.Port == "" {
		errs = append(errs, errors.New("appEnvMode.port wajib diisi"))
	}
	if c.PolicyService.BaseURL == "" {
		errs = append(errs, errors.New("policyService.baseUrl wajib diisi"))
	}
	if c.PolicyService.Timeout <= 0 {
		errs = append(errs, errors.New("policyService.timeout harus > 0"))
	}
	errs = append(errs, c.Database.validate()...)
	return errors.Join(errs...)
}

func (d Database) validate() []error {
	var errs []error
	if d.Host == "" {
		errs = append(errs, errors.New("database.host wajib diisi"))
	}
	if d.Port <= 0 {
		errs = append(errs, fmt.Errorf("database.port tidak valid: %d", d.Port))
	}
	if d.User == "" {
		errs = append(errs, errors.New("database.user wajib diisi"))
	}
	if d.Name == "" {
		errs = append(errs, errors.New("database.name wajib diisi"))
	}
	if d.MaxConns <= 0 {
		errs = append(errs, fmt.Errorf("database.maxConns harus > 0: %d", d.MaxConns))
	}
	if d.ConnTimeout <= 0 {
		errs = append(errs, errors.New("database.connTimeout harus > 0"))
	}
	return errs
}
