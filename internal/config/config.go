package config

import (
	"fmt"
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Redis     RedisConfig     `yaml:"redis"`
	JWT       JWTConfig       `yaml:"jwt"`
	Scheduler SchedulerConfig `yaml:"scheduler"`
}

type ServerConfig struct { Port int; Mode string }
type DatabaseConfig struct { Host, User, Password, DBName, SSLMode string; Port int }
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}
type RedisConfig struct { Host, Password string; Port, DB int }
func (r RedisConfig) Addr() string { return fmt.Sprintf("%s:%d", r.Host, r.Port) }
type JWTConfig struct { Secret string; ExpireHours int }
type SchedulerConfig struct {
	Workers            int `yaml:"workers"`
	MaxConcurrent      int `yaml:"max_concurrent"`
	TaskTimeout        int `yaml:"task_timeout"`
	HeartbeatInterval  int `yaml:"heartbeat_interval"`
	RetryMax           int `yaml:"retry_max"`
	RetryBackoff       int `yaml:"retry_backoff"`
	LockTTL            int `yaml:"lock_ttl"`
	QueuePrefix        string `yaml:"queue_prefix"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil { return nil, err }
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil { return nil, err }
	return cfg, nil
}
