package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"template/pkg/logger"

	"github.com/BurntSushi/toml"
	"github.com/go-playground/validator/v10"
)

// Cfg is the global configuration instance
var Cfg Config

// Config represents the complete application configuration
type Config struct {
	Production bool   `toml:"production"`
	Version    string `toml:"version"`

	Service  ServiceConfig  `toml:"service"`
	Server   ServerConfig   `toml:"server"`
	Database DatabaseConfig `toml:"database"`
}

// ServiceConfig holds service-related configuration
type ServiceConfig struct {
	Logger LoggerConfig `toml:"logger"`
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level         string               `toml:"level" validate:"required,oneof=debug info warn error"`
	Tag           string               `toml:"tag"`
	Stdout        bool                 `toml:"stdout"`
	UseECS        bool                 `toml:"use_ecs"`
	EnableAPM     bool                 `toml:"enable_apm"`
	EnableCaller  bool                 `toml:"enable_caller"`
	StacktraceMin string               `toml:"stacktrace_min"`
	Sampling      LoggerSamplingConfig `toml:"sampling"`
	File          LoggerFileConfig     `toml:"file"`
	Logstash      LoggerLogstashConfig `toml:"logstash"`
}

// LoggerSamplingConfig holds logger sampling configuration
type LoggerSamplingConfig struct {
	Enable     bool   `toml:"enable"`
	Tick       string `toml:"tick"`
	First      int    `toml:"first"`
	Thereafter int    `toml:"thereafter"`
}

// LoggerFileConfig holds logger file configuration
type LoggerFileConfig struct {
	Enable    bool     `toml:"enable"`
	Filename  string   `toml:"filename"`
	ReopenSig []string `toml:"reopen_sig"`
	Dir       string   `toml:"dir"`
}

// LoggerLogstashConfig holds logger logstash configuration
type LoggerLogstashConfig struct {
	Enable      bool   `toml:"enable"`
	Host        string `toml:"host"`
	Port        string `toml:"port"`
	QueueSize   int    `toml:"queue_size"`
	DialTimeout string `toml:"dial_timeout"`
	DropOnFull  bool   `toml:"drop_on_full"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Rest RESTConfig `toml:"rest"`
	Grpc GRPCConfig `toml:"grpc"`
}

// RESTConfig represents REST API server configuration
type RESTConfig struct {
	Host         string `toml:"host" validate:"required"`
	Port         int    `toml:"port" validate:"required,min=1,max=65535"`
	InternalPort int    `toml:"internal_port" validate:"min=1,max=65535"`
}

// GRPCConfig represents gRPC server configuration
type GRPCConfig struct {
	Host string `toml:"host" validate:"required"`
	Port int    `toml:"port" validate:"required,min=1,max=65535"`
}

// DatabaseConfig holds all database configurations
type DatabaseConfig struct {
	WPostgres PostgresConfig `toml:"write_postgres"`
	RPostgres PostgresConfig `toml:"read_postgres"`
	Redis     RedisConfig    `toml:"redis"`
	MongoDB   MongoDBConfig  `toml:"mongodb"`
}

// PostgresConfig represents PostgreSQL database configuration
type PostgresConfig struct {
	Host            string `toml:"host" validate:"required"`
	Port            int    `toml:"port" validate:"required,min=1,max=65535"`
	User            string `toml:"user" validate:"required"`
	Password        string `toml:"password" validate:"required"`
	Name            string `toml:"name" validate:"required"`
	SSLMode         string `toml:"ssl_mode"`
	MaxOpenConns    int    `toml:"max_open_conns"`
	MaxIdleConns    int    `toml:"max_idle_conns"`
	ConnMaxLifetime string `toml:"conn_max_lifetime"`
	ConnMaxIdleTime string `toml:"conn_max_idle_time"`
}

// RedisConfig represents Redis configuration
type RedisConfig struct {
	Host         string `toml:"host" validate:"required"`
	Port         int    `toml:"port" validate:"required,min=1,max=65535"`
	Password     string `toml:"password"`
	DB           int    `toml:"db"`
	PoolSize     int    `toml:"pool_size"`
	MinIdleConns int    `toml:"min_idle_conns"`
	DialTimeout  string `toml:"dial_timeout"`
	ReadTimeout  string `toml:"read_timeout"`
	WriteTimeout string `toml:"write_timeout"`
}

// MongoDBConfig represents MongoDB configuration
type MongoDBConfig struct {
	URI            string `toml:"uri" validate:"required"`
	Database       string `toml:"database" validate:"required"`
	MaxPoolSize    int    `toml:"max_pool_size"`
	MinPoolSize    int    `toml:"min_pool_size"`
	ConnectTimeout string `toml:"connect_timeout"`
	SocketTimeout  string `toml:"socket_timeout"`
}

// Validate validates the configuration struct
func (c *Config) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		for _, e := range err.(validator.ValidationErrors) {
			return fmt.Errorf("config validation failed: field '%s' - rule '%s'", e.Field(), e.Tag())
		}
	}

	// Set default values
	if strings.TrimSpace(c.Database.WPostgres.SSLMode) == "" {
		c.Database.WPostgres.SSLMode = "disable"
	}
	if strings.TrimSpace(c.Database.RPostgres.SSLMode) == "" {
		c.Database.RPostgres.SSLMode = "disable"
	}

	return nil
}

// ParseConfig reads and parses the TOML configuration file
func ParseConfig(path string, cfg *Config) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	if _, err := toml.Decode(string(content), cfg); err != nil {
		return fmt.Errorf("failed to decode config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	return nil
}

// MustParseConfig reads and parses the configuration file and panics on error
func MustParseConfig(path string, cfg *Config) {
	if err := ParseConfig(path, cfg); err != nil {
		log.Fatal(err)
	}
}

// CastToLoggerConfig converts ServiceConfig.Logger to pkg/logger.Config
func (c *Config) CastToLoggerConfig() logger.Config {
	return logger.Config{
		Level:        c.Service.Logger.Level,
		Tag:          c.Service.Logger.Tag,
		IsLocal:      !c.Production,
		EnableAPM:    c.Service.Logger.EnableAPM,
		EnableCaller: c.Service.Logger.EnableCaller,
		UseECS:       c.Service.Logger.UseECS,
		File: struct {
			Enable   bool
			Filename string
			Perm     os.FileMode
		}{
			Enable:   c.Service.Logger.File.Enable,
			Filename: c.Service.Logger.File.Filename,
			Perm:     0644,
		},
	}
}
