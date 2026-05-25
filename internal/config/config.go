package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	NATSURL      string
	NATSSubject  string
	HTTPAddr     string
	WindowSize   time.Duration
	BucketCount  int
	MaxTopN      int
}

func Load() *Config {
	return &Config{
		NATSURL:     env("NATS_URL", "nats://localhost:4222"),
		NATSSubject: env("NATS_SUBJECT", "search.events"),
		HTTPAddr:    env("HTTP_ADDR", ":8080"),
		WindowSize:  5 * time.Minute,
		BucketCount: 300,
		MaxTopN:     100,
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
