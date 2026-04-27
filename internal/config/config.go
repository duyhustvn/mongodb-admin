package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig    `mapstructure:"server"`
	MongoDB    MongoDBConfig   `mapstructure:"mongodb"`
	Thresholds ThresholdConfig `mapstructure:"thresholds"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Env  string `mapstructure:"env"`
}

type MongoDBConfig struct {
	Clusters []ClusterConfig `mapstructure:"clusters"`
}

type ClusterConfig struct {
	Name                string     `mapstructure:"name"`
	Hosts               []string   `mapstructure:"hosts"`
	Auth                AuthConfig `mapstructure:"auth"`
	PollIntervalSeconds int        `mapstructure:"poll_interval_seconds"`
}

type AuthConfig struct {
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	AuthSource string `mapstructure:"auth_source"`
}

type ThresholdConfig struct {
	ReplicationLagWarnSeconds     float64 `mapstructure:"replication_lag_warn_seconds"`
	ReplicationLagCriticalSeconds float64 `mapstructure:"replication_lag_critical_seconds"`
	OplogHeadroomWarnHours        float64 `mapstructure:"oplog_headroom_warn_hours"`
	ConnectionSpikeRatio          float64 `mapstructure:"connection_spike_ratio"`
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.mongo-admin")

	// Env override: MONGO_ADMIN_SERVER_PORT, MONGO_ADMIN_MONGODB_CLUSTERS_0_AUTH_PASSWORD, etc.
	viper.SetEnvPrefix("MONGO_ADMIN")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("config error: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("config unmarshal: %v", err)
	}
	return &cfg
}
