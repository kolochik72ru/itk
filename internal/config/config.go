package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort           string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	WorkerChannelSize int
	WorkerIdleTTL     time.Duration
}

func Load() *Config {
	_ = godotenv.Load("config.env")

	chSize := getenvInt("WORKER_CHANNEL_SIZE", 1024)
	ttlStr := getEnv("WORKER_IDLE_TTL", "60s")
	ttl, err := time.ParseDuration(ttlStr)
	if err != nil {
		log.Printf("invalid WORKER_IDLE_TTL=%s, defaulting 60s", ttlStr)
		ttl = 60 * time.Second
	}

	return &Config{
		AppPort:           getEnv("APP_PORT", "8080"),
		DBHost:            getEnv("DB_HOST", "db"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "wallet"),
		DBPassword:        getEnv("DB_PASSWORD", "wallet"),
		DBName:            getEnv("DB_NAME", "wallet"),
		DBSSLMode:         getEnv("DB_SSLMODE", "disable"),
		WorkerChannelSize: chSize,
		WorkerIdleTTL:     ttl,
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return def
}
