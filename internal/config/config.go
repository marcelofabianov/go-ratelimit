package config

import (
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type LimitConfig struct {
	MaxRequests   int           `mapstructure:"max_requests"`
	BlockDuration time.Duration `mapstructure:"block_duration"`
}

type Config struct {
	HTTPPort        string                 `mapstructure:"http_port"`
	RedisAddr       string                 `mapstructure:"redis_addr"`
	RedisPassword   string                 `mapstructure:"redis_password"`
	RedisDB         int                    `mapstructure:"redis_db"`
	IPLimit         LimitConfig            `mapstructure:"ip_limit"`
	TokenLimits     map[string]LimitConfig `mapstructure:"token_limits"`
	RateLimitWindow time.Duration          `mapstructure:"rate_limit_window"`
}

func Load() (*Config, error) {
	godotenv.Load()

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.SetDefault("http_port", "8080")
	viper.SetDefault("redis_addr", "localhost:6379")
	viper.SetDefault("redis_password", "")
	viper.SetDefault("redis_db", 0)
	viper.SetDefault("ip_limit.max_requests", 5)
	viper.SetDefault("ip_limit.block_duration", "1m")
	viper.SetDefault("rate_limit_window", "1s")

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
