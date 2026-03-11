package config

import (
	"os"
)

type Config struct {
	ServerPort string
	Registry   RegistryConfig
}

type RegistryConfig struct {
	URL      string
	Username string
	Password string
}

func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		Registry: RegistryConfig{
			URL:      getEnv("REGISTRY_URL", "zot.dhlaptop.duckdns.org"),
			Username: getEnv("REGISTRY_USERNAME", "admin"),
			Password: getEnv("REGISTRY_PASSWORD", "admin"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
