package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	KafkaBrokers    []string
	KafkaTopic      string
	CollectionEvery time.Duration
	TargetPattern   string
	HostOverride    string
}

func Load() (Config, error) {
	brokersRaw := strings.TrimSpace(getEnv("KAFKA_BROKERS", "kafka:9092"))
	brokers := splitAndTrim(brokersRaw)
	if len(brokers) == 0 {
		return Config{}, fmt.Errorf("KAFKA_BROKERS is empty")
	}

	intervalSec, err := strconv.Atoi(strings.TrimSpace(getEnv("COLLECTION_INTERVAL_SECONDS", "5")))
	if err != nil || intervalSec <= 0 {
		return Config{}, fmt.Errorf("invalid COLLECTION_INTERVAL_SECONDS: %v", err)
	}

	return Config{
		KafkaBrokers:    brokers,
		KafkaTopic:      strings.TrimSpace(getEnv("KAFKA_TOPIC", "monitoring.events")),
		CollectionEvery: time.Duration(intervalSec) * time.Second,
		TargetPattern:   strings.TrimSpace(getEnv("TARGET_PROCESS_PATTERN", "java")),
		HostOverride:    strings.TrimSpace(os.Getenv("HOST_ID")),
	}, nil
}

func getEnv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func splitAndTrim(raw string) []string {
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

