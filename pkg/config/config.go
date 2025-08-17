package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// AppConfig holds all configuration knobs for the application.
// It is intentionally simple and small to keep the framework lightweight.
type AppConfig struct {
	AppName   string          `mapstructure:"app_name"`
	Env       string          `mapstructure:"env"`
	HTTP      HTTPConfig      `mapstructure:"http"`
	GRPC      GRPCConfig      `mapstructure:"grpc"`
	Database  DBConfig        `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	Metrics   MetricsConfig   `mapstructure:"metrics"`
	Registry  RegistryConfig  `mapstructure:"registry"`
	Swagger   SwaggerConfig   `mapstructure:"swagger"`
	Telemetry TelemetryConfig `mapstructure:"telemetry"`
}

type HTTPConfig struct {
	Addr            string `mapstructure:"addr"`
	ReadTimeoutSec  int    `mapstructure:"read_timeout_sec"`
	WriteTimeoutSec int    `mapstructure:"write_timeout_sec"`
	Engine          string `mapstructure:"engine"` // gin|native (reserved)
}

type GRPCConfig struct {
	Addr string `mapstructure:"addr"`
}

type DBConfig struct {
	Driver string `mapstructure:"driver"` // mysql|postgres|sqlite
	DSN    string `mapstructure:"dsn"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Path    string `mapstructure:"path"`
}

type RegistryConfig struct {
	Type    string `mapstructure:"type"`    // noop|consul
	Address string `mapstructure:"address"` // e.g. 127.0.0.1:8500
}

type SwaggerConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Doc      string `mapstructure:"doc"`
	Provider string `mapstructure:"provider"` // file|swaggo
}

type TelemetryConfig struct {
	Enabled      bool    `mapstructure:"enabled"`
	Endpoint     string  `mapstructure:"endpoint"`      // OTLP HTTP endpoint, e.g. http://localhost:4318
	SamplerRatio float64 `mapstructure:"sampler_ratio"` // 0..1
}

// Load reads configuration from env, then optional file path. File may be JSON, YAML, or TOML.
func Load(optionalConfigPaths ...string) (*AppConfig, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetEnvPrefix("FORGE")
	v.AutomaticEnv()

	// Defaults
	v.SetDefault("app_name", "forge-app")
	v.SetDefault("env", "dev")
	v.SetDefault("http.addr", ":8080")
	v.SetDefault("http.read_timeout_sec", 15)
	v.SetDefault("http.write_timeout_sec", 15)
	v.SetDefault("http.engine", "native")
	v.SetDefault("grpc.addr", ":9090")
	v.SetDefault("metrics.enabled", true)
	v.SetDefault("metrics.path", "/metrics")
	v.SetDefault("registry.type", "noop")
	v.SetDefault("swagger.enabled", false)
	v.SetDefault("swagger.doc", "configs/openapi.json")
	v.SetDefault("swagger.provider", "file")
	v.SetDefault("telemetry.enabled", false)
	v.SetDefault("telemetry.endpoint", "http://localhost:4318")
	v.SetDefault("telemetry.sampler_ratio", 1.0)

	if len(optionalConfigPaths) > 0 && optionalConfigPaths[0] != "" {
		path := optionalConfigPaths[0]
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
	}

	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}
