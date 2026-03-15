package config

import (
	"os"
)

type Config struct {
	GatewayURL    string
	GatewayWS     string
	GatewayToken  string
	GiteaURL      string
	GiteaUser     string
	GiteaPassword string
	Port          string
	RootDir       string
}

func Load() *Config {
	return &Config{
		GatewayURL:    getEnv("GATEWAY_URL", "http://localhost:18789"),
		GatewayWS:     getEnv("GATEWAY_WS", "ws://localhost:18789"),
		GatewayToken:  getEnv("OPENCLAW_GATEWAY_TOKEN", "openclaw-dev-token"),
		GiteaURL:      getEnv("GITEA_URL", "http://localhost:3000"),
		GiteaUser:     getEnv("GITEA_USER", "tang"),
		GiteaPassword: getEnv("GITEA_PASSWORD", "12345678"),
		Port:          getEnv("PORT", "5000"),
		RootDir:       getEnv("ROOT_DIR", "/app"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
