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

// Load reads configuration from backend/.env (if present) first,
// then falls back to environment variables, finally using defaults.
func Load() *Config {
	envFile := loadDotEnv(".env")

	return &Config{
		Env:           getValue(envFile, "APP_ENV", "dev"),
		Host:          getValue(envFile, "APP_HOST", "0.0.0.0"),
		Port:          getValue(envFile, "APP_PORT", "8080"),
		JwtSecret:     getValue(envFile, "JWT_SECRET", "dev-secret"),
		MySQLDsn:      getValue(envFile, "MYSQL_DSN", "root:123456@tcp(127.0.0.1:3306)/smart_resume?parseTime=true"),
		PublicBaseURL: strings.TrimRight(getValue(envFile, "PUBLIC_BASE_URL", ""), "/"),
		AiProvider:    getValue(envFile, "AI_PROVIDER", "gpt"),
		AiApiKey:      getValue(envFile, "AI_API_KEY", ""),
	}
}

func (c *Config) ServerAddr() string {
	return c.Host + ":" + c.Port
}

func loadDotEnv(path string) map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		return m
	}
	lines := strings.Split(string(b), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		v = strings.Trim(v, "\"')")
		m[k] = v
	}
	return m
}

func getValue(m map[string]string, key, fallback string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
