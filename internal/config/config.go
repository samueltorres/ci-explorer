package config

import "os"

type Config struct {
	DataDir       string
	Addr          string
	DefaultBranch string
}

func Load() Config {
	return Config{
		DataDir:       envOrDefault("CI_EXPLORER_DATA_DIR", "devdata/mock"),
		Addr:          envOrDefault("CI_EXPLORER_ADDR", ":8080"),
		DefaultBranch: envOrDefault("CI_EXPLORER_DEFAULT_BRANCH", "main"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
