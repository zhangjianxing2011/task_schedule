package config

import (
	"log"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/spf13/viper"
)

const DefaultDomainCron = "0 10 * * *"

var Beijing = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	return loc
}()

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	TOTP      TOTPConfig      `mapstructure:"totp"`
	Scheduler SchedulerConfig `mapstructure:"scheduler"`
}

type ServerConfig struct {
	Port    int    `mapstructure:"port"`
	Mode    string `mapstructure:"mode"`
	BaseURL string `mapstructure:"base_url"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret string        `mapstructure:"secret"`
	Expire time.Duration `mapstructure:"expire"`
}

type TOTPConfig struct {
	EncryptKey string `mapstructure:"encrypt_key"`
}

type SchedulerConfig struct {
	DomainCheckCron   string `mapstructure:"domain_check_cron"`
	ReminderCheckCron string `mapstructure:"reminder_check_cron"`
}

var AppConfig *Config

func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.AddConfigPath("config")
		v.AddConfigPath(".")
		v.SetConfigName("config")
		v.SetConfigType("yaml")
	}

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set defaults
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.base_url", "http://localhost:8080")
	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "data/app.db")
	v.SetDefault("jwt.secret", "task-schedule-secret-key-2026-safe")
	v.SetDefault("jwt.expire", 168*time.Hour)
	v.SetDefault("totp.encrypt_key", "12345678901234567890123456789012")
	v.SetDefault("scheduler.domain_check_cron", DefaultDomainCron)
	v.SetDefault("scheduler.reminder_check_cron", "0 8 * * *")

	if err := v.ReadInConfig(); err != nil {
		log.Printf("Config file not found, using defaults/env: %v", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	AppConfig = &cfg
	return &cfg, nil
}
