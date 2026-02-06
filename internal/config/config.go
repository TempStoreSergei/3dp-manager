package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port    int
	DBPath  string
	Debug   bool
	Secret  string
	WebPath string
}

func Load() *Config {
	return &Config{
		Port:    getEnvInt("PORT", 3000),
		DBPath:  getEnv("DB_PATH", "/etc/3dp-manager/3dp.db"),
		Debug:   getEnvBool("DEBUG", false),
		Secret:  getEnv("SECRET", "SECRET_KEY_CHANGE_ME"),
		WebPath: getEnv("WEB_PATH", "web"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
