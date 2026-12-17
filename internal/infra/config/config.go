package config

import "os"

// Config holds application-level configuration loaded from environment variables.
type Config struct {
	ServerAddr string
	DBPath     string
	GinMode    string
}

// Load returns a Config populated with environment variables or sensible defaults.
func Load() Config {
	return Config{
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		DBPath:     getEnv("DB_PATH", "gem_movies.db"),
		GinMode:    getEnv("GIN_MODE", "debug"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
