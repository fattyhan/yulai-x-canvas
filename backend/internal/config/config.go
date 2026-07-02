package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  int
	DBType      string
	DBHost      string
	DBPort      int
	DBUser      string
	DBPassword  string
	DBName      string
	DBCharset   string
	DBDebug     bool
	CrawlOnBoot bool
}

func Load() *Config {
	_ = godotenv.Load() // ignore error if .env missing

	cfg := &Config{
		ServerPort:  getEnvInt("SERVER_PORT", 8080),
		DBType:      getEnv("DB_TYPE", "mysql"),
		DBHost:      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:      getEnvInt("DB_PORT", 3306),
		DBUser:      getEnv("DB_USER", "root"),
		DBPassword:  getEnv("DB_PASSWORD", ""),
		DBName:      getEnv("DB_NAME", "yulai_api"),
		DBCharset:   getEnv("DB_CHARSET", "utf8mb4"),
		DBDebug:     getEnvBool("DB_DEBUG", false),
		CrawlOnBoot: getEnvBool("CRAWL_ON_BOOT", true),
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
