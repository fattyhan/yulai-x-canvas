package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort                  int
	ServerBaseURL               string
	WebBaseURL                  string
	GatewayWebBaseURL           string
	GatewayAPIBaseURL           string
	GatewayRelayBaseURL         string
	GatewayProxyLogBody         bool
	GatewayProxyLogBodyMaxBytes int
	SessionSecret               string
	CookieSecure                bool
	DBType                      string
	DBHost                      string
	DBPort                      int
	DBUser                      string
	DBPassword                  string
	DBName                      string
	DBCharset                   string
	DBDebug                     bool
	CrawlOnBoot                 bool
}

func Load() *Config {
	_ = godotenv.Load() // ignore error if .env missing
	gatewayAPIBaseURL := cleanBaseURL(getEnv("GATEWAY_API_BASE_URL", getEnv("GATEWAY_BASE_URL", "http://localhost:3000")))

	cfg := &Config{
		ServerPort:                  getEnvInt("SERVER_PORT", 1800),
		ServerBaseURL:               getEnv("SERVER_BASE_URL", ""),
		WebBaseURL:                  getEnv("WEB_BASE_URL", "http://localhost:1900"),
		GatewayWebBaseURL:           cleanBaseURL(getEnv("GATEWAY_WEB_BASE_URL", "http://localhost:5173")),
		GatewayAPIBaseURL:           gatewayAPIBaseURL,
		GatewayRelayBaseURL:         cleanRelayBaseURL(getEnv("GATEWAY_RELAY_BASE_URL", defaultGatewayRelayBaseURL(gatewayAPIBaseURL))),
		GatewayProxyLogBody:         getEnvBool("GATEWAY_PROXY_LOG_BODY", true),
		GatewayProxyLogBodyMaxBytes: getEnvInt("GATEWAY_PROXY_LOG_BODY_MAX_BYTES", 8192),
		SessionSecret:               getEnv("SESSION_SECRET", "canvas-dev-session-secret"),
		CookieSecure:                getEnvBool("COOKIE_SECURE", false),
		DBType:                      getEnv("DB_TYPE", "mysql"),
		DBHost:                      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:                      getEnvInt("DB_PORT", 3306),
		DBUser:                      getEnv("DB_USER", "root"),
		DBPassword:                  getEnv("DB_PASSWORD", ""),
		DBName:                      getEnv("DB_NAME", "yulai_api"),
		DBCharset:                   getEnv("DB_CHARSET", "utf8mb4"),
		DBDebug:                     getEnvBool("DB_DEBUG", false),
		CrawlOnBoot:                 getEnvBool("CRAWL_ON_BOOT", true),
	}
	return cfg
}

func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBCharset)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}
	return fallback
}

func cleanBaseURL(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), "/")
}

func cleanRelayBaseURL(value string) string {
	baseURL := cleanBaseURL(value)
	if baseURL == "" {
		return ""
	}
	lower := strings.ToLower(baseURL)
	if strings.HasSuffix(lower, "/v1") || strings.HasSuffix(lower, "/v1beta") {
		return baseURL
	}
	return baseURL + "/v1"
}

func defaultGatewayRelayBaseURL(apiBaseURL string) string {
	apiBaseURL = cleanBaseURL(apiBaseURL)
	if apiBaseURL == "" {
		return "http://localhost:3000/v1"
	}
	return apiBaseURL + "/v1"
}
