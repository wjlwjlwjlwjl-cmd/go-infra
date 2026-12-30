package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Postgres PostgresConfig `yaml:"postgres"`
	Redis    RedisConfig    `yaml:"redis"`
	Mail     MailConfig     `yaml:"mail"`
	Nacos    NacosConfig    `yaml:"nacos"`
}

type ServerConfig struct {
	Ip      string `yaml:"ip"`
	Port    uint64    `yaml:"port"`
	GinMode string `yaml:"gin_mode"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	Port     uint   `yaml:"port"`
	DryRun   bool   `yaml:"dry_run"`
}

type RedisConfig struct {
	Addr string `yaml:"addr"`
}

type MailConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type NacosConfig struct {
	ServiceName string  `yaml:"service_name"` // 服务名
	Namespace   string  `yaml:"namespace"`    // 命名空间 id
	TimeoutMs   uint64  `yaml:"timeout_ms"`   // 超时时间
	User        string  `yaml:"user"`         // 用户名
	Password    string  `yaml:"password"`     // 密码
	Ip          string  `yaml:"ip"`           // nacos server ip
	Port        uint64  `yaml:"port"`         // nacos server port
	Weight      float64 `yaml:"weight"`       // 权重
	Ephemeral   bool    `yaml:"ephemeral"`    // 是否临时实例，默认为 false 即可，不健康的由 nacos 剔除下限
}

func (s ServerConfig) ListenAddr() string {
	return fmt.Sprintf(":%d", s.Port)
}

// Load 读取 YAML 配置。path 为空时使用环境变量 USER_SERVICE_CONFIG，或按常见工作目录尝试默认路径。
func Load(path string) (*Config, error) {
	if path == "" {
		path = resolveConfigPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

func resolveConfigPath() string {
	if p := os.Getenv("USER_SERVICE_CONFIG"); p != "" {
		return p
	}
	candidates := []string{
		filepath.Join("internel", "config", "config.yaml"),
		filepath.Join("..", "internel", "config", "config.yaml"),
		filepath.Join("services", "user-service", "internel", "config", "config.yaml"),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return candidates[1]
}
