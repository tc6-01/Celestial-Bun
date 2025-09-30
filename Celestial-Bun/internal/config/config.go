package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config 应用配置
type Config struct {
	// 数据库配置
	Database DatabaseConfig `json:"database"`

	// AI配置
	AI AIConfig `json:"ai"`

	// 服务器配置
	Server ServerConfig `json:"server"`

	// 日志配置
	Log LogConfig `json:"log"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type string `json:"type"` // sqlite, mysql, postgres
	DSN  string `json:"dsn"`  // 数据源名称
	Path string `json:"path"` // SQLite文件路径
}

// AIConfig AI服务配置
type AIConfig struct {
	Provider string `json:"provider"` // openai, claude, etc.
	APIKey   string `json:"api_key"`
	Model    string `json:"model"`    // gpt-4, gpt-3.5-turbo, etc.
	BaseURL  string `json:"base_url"` // 自定义API端点
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	Mode string `json:"mode"` // debug, release
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `json:"level"`  // debug, info, warn, error
	Format string `json:"format"` // json, text
	Output string `json:"output"` // stdout, file
	File   string `json:"file"`   // 日志文件路径
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".celestial-bun")

	return &Config{
		Database: DatabaseConfig{
			Type: "sqlite",
			Path: filepath.Join(dataDir, "celestial.db"),
		},
		AI: AIConfig{
			Provider: "openai",
			Model:    "gpt-4",
			APIKey:   os.Getenv("OPENAI_API_KEY"),
		},
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
			Mode: "debug",
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		},
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	// 验证数据库配置
	if c.Database.Type == "sqlite" && c.Database.Path == "" {
		return fmt.Errorf("SQLite数据库路径不能为空")
	}

	// 验证AI配置
	if c.AI.APIKey == "" {
		return fmt.Errorf("AI API Key不能为空，请设置OPENAI_API_KEY环境变量或使用--api-key参数")
	}

	// 验证服务器配置
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("服务器端口必须在1-65535之间")
	}

	return nil
}

// EnsureDataDir 确保数据目录存在
func (c *Config) EnsureDataDir() error {
	if c.Database.Type == "sqlite" {
		dir := filepath.Dir(c.Database.Path)
		return os.MkdirAll(dir, 0755)
	}
	return nil
}

// GetDSN 获取数据库连接字符串
func (c *Config) GetDSN() string {
	switch c.Database.Type {
	case "sqlite":
		return c.Database.Path
	case "mysql", "postgres":
		return c.Database.DSN
	default:
		return c.Database.Path
	}
}
