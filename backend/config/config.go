package config

import (
	"os"
	"strings"
)

type Config struct {
	Env           string
	Host          string
	Port          string
	JwtSecret     string
	MySQLDsn      string
	PublicBaseURL string
	AiProvider    string
	AiApiKey      string
}

func Load() *Config {
	return &Config{
		Env:           getEnv("APP_ENV", "dev"),
		Host:          getEnv("APP_HOST", "0.0.0.0"),
		Port:          getEnv("APP_PORT", "8080"),
		JwtSecret:     getEnv("JWT_SECRET", "dev-secret"),
		MySQLDsn:      getEnv("MYSQL_DSN", "many:Welcome12@tcp(127.0.0.1:3306)/smart_resume?parseTime=true"),
		PublicBaseURL: strings.TrimRight(getEnv("PUBLIC_BASE_URL", ""), "/"),
		AiProvider:    getEnv("AI_PROVIDER", "gpt"),
		AiApiKey:      getEnv("AI_API_KEY", ""),
	}
}

func (c *Config) ServerAddr() string {
	return c.Host + ":" + c.Port
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
