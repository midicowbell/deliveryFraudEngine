package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

type Confing struct {
	Env           string
	HTTPort       string
	PostgresDSN   string
	EngineTimeout time.Duration
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
}

func Load() *Confing {
	loadDotEnv(".env")

	return &Confing{
		Env:           getEnv("APP_ENV", "LOCAL"),
		HTTPort:       getEnv("HTTP_PORT", "8080"),
		PostgresDSN:   getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/antifraud?sslmode=disable"),
		EngineTimeout: getEnvDuration("HTTP_TIMEOUT_MS", 50),
		ReadTimeout:   getEnvDurationSec("HTTP_READ_TIMEOUT_SEC", 5),
		WriteTimeout:  getEnvDurationSec("HTTP_WRITE_TIMEOUT_SEC", 5),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getEnvDuration(key string, fallbackMs int) time.Duration {
	valStr := strings.TrimSpace(os.Getenv(key))

	if valStr == "" {
		return time.Duration(fallbackMs) * time.Millisecond
	}

	val, err := strconv.Atoi(valStr)

	if err != nil || val <= 0 {
		return time.Duration(fallbackMs) * time.Millisecond
	}

	return time.Duration(val) * time.Millisecond
}

func getEnvDurationSec(key string, fallbackSec int) time.Duration {
	valStr := strings.TrimSpace(os.Getenv(key))
	if valStr == "" {
		return time.Duration(fallbackSec) * time.Second
	}

	val, err := strconv.Atoi(valStr)
	if err != nil || val <= 0 {
		return time.Duration(fallbackSec) * time.Second
	}

	return time.Duration(val) * time.Second
}

func loadDotEnv(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)

		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}

	}

}
