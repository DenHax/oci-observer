package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort       string
	RegistryURL      string
	RegistryUsername string
	RegistryPassword string
	ValKeyAddr       string
	LogLevel         string
	LogFormat        string
	StaticPath       string
}

func Load() *Config {
	return &Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		RegistryURL:      getEnv("REGISTRY_URL", "zot.dhlaptop.duckdns.org"),
		RegistryUsername: getEnv("REGISTRY_USERNAME", "admin"),
		RegistryPassword: getEnv("REGISTRY_PASSWORD", "admin"),
		ValKeyAddr:       getEnv("VALKEY_ADDR", "localhost:6379"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		LogFormat:        getEnv("LOG_FORMAT", "stdout"),
		StaticPath:       getEnv("STATIC_PATH", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
