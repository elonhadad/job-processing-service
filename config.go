package main

import (
	"os"
	"time"
)

func getEnvOrDefault(key, fallback string) string {
	val, exist := os.LookupEnv(key)

	if exist && val != "" {
		return val
	}

	return fallback
}

func getDurationOrDefault(key string, fallback time.Duration) time.Duration {
	val := os.Getenv(key)
	duration, err := time.ParseDuration(val)

	if err != nil || duration <= 0 {
		return fallback
	}

	return duration
}
