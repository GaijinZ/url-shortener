package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Host           string
	Port           string
	RedisHost      string
	RedisPort      string
	ShortURLMaxLen int
}

func LoadFromEnv() (*Config, error) {
	cfg := &Config{}

	cfg.Host = os.Getenv("API_HOST")
	cfg.Port = os.Getenv("API_PORT")
	if cfg.Host == "" || cfg.Port == "" {
		return nil, fmt.Errorf("API_HOST and API_PORT must be set")
	}

	cfg.RedisHost = os.Getenv("REDIS_HOST")
	cfg.RedisPort = os.Getenv("REDIS_PORT")
	if cfg.RedisHost == "" || cfg.RedisPort == "" {
		return nil, fmt.Errorf("REDIS_HOST and REDIS_PORT must be set")
	}

	shortMaxLen := os.Getenv("SHORT_URL_MAX_LEN")
	n, err := strconv.Atoi(shortMaxLen)
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("SHORT_URL_MAX_LEN must be a positive integer")
	}
	cfg.ShortURLMaxLen = n

	return cfg, nil
}
