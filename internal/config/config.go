package config

import (
	"os"
	"time"
)

// EnvOrDefault returns a nonempty environment value or the fallback.
func EnvOrDefault(key, fallback string) string {
	val, exist := os.LookupEnv(key)

	if exist && val != "" {
		return val
	}

	return fallback
}

// DurationOrDefault returns a positive duration from the environment or the fallback.
func DurationOrDefault(key string, fallback time.Duration) time.Duration {
	val := os.Getenv(key)
	duration, err := time.ParseDuration(val)

	if err != nil || duration <= 0 {
		return fallback
	}

	return duration
}
