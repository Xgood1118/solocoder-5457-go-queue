package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        string
	CallConfig  CallConfig
	RateLimit   RateLimitConfig
	RemindConfig RemindConfig
}

type CallConfig struct {
	MaxCallAttempts int
	CallInterval time.Duration
	TableWaitTimeout time.Duration
}

type RateLimitConfig struct {
	WeekendEnabled bool
	WeekendCallsPerMinute int
}

type RemindConfig struct {
	OrderRemindMinutes time.Duration
}

var AppConfig *Config

func Load() *Config {
	AppConfig = &Config{
		Port: getEnv("PORT", "8080"),
		CallConfig: CallConfig{
			MaxCallAttempts:  getEnvInt("MAX_CALL_ATTEMPTS", 3),
			CallInterval:     time.Duration(getEnvInt("CALL_INTERVAL_MINUTES", 5)) * time.Minute,
			TableWaitTimeout:  time.Duration(getEnvInt("TABLE_WAIT_TIMEOUT_MINUTES", 15)) * time.Minute,
		},
		RateLimit: RateLimitConfig{
			WeekendEnabled:        getEnvBool("WEEKEND_RATE_LIMIT_ENABLED", true),
			WeekendCallsPerMinute: getEnvInt("WEEKEND_CALLS_PER_MINUTE", 1),
		},
		RemindConfig: RemindConfig{
			OrderRemindMinutes: time.Duration(getEnvInt("ORDER_REMIND_MINUTES", 20)) * time.Minute,
		},
	}
	return AppConfig
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
