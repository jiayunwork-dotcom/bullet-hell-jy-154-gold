package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort   string
	RedisAddr    string
	GameTickRate int
	ScreenWidth  float64
	ScreenHeight float64
}

func Load() *Config {
	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
		GameTickRate: getEnvInt("GAME_TICK_RATE", 60),
		ScreenWidth:  800,
		ScreenHeight: 600,
	}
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
