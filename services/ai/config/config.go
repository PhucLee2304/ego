package config

import (
	"fmt"
	"os"

	"ego/platform/logger"
)

type AppConfig struct {
	Port                string
	Mode                string
	IdentityServiceAddr string
	GeminiAPIKey        string
	GeminiModel         string
	DBHost              string
	DBPort              string
	DBUser              string
	DBPassword          string
	DBName              string
	DSN                 string
}

func LoadAppConfig() *AppConfig {
	model := mustEnv("GEMINI_MODEL")
	if model == "" || model == "gemini-2.5-flash" || model == "gemini-2.5-flash-lite" {
		model = "gemini-flash-lite-latest"
	}
	cfg := &AppConfig{
		Port:                mustEnv("APP_PORT"),
		Mode:                mustEnv("APP_MODE"),
		IdentityServiceAddr: mustEnv("IDENTITY_SERVICE_ADDR"),
		GeminiAPIKey:        mustEnv("GEMINI_API_KEY"),
		GeminiModel:         model,
		DBHost:              mustEnv("DB_HOST"),
		DBPort:              mustEnv("DB_PORT"),
		DBUser:              mustEnv("DB_USER"),
		DBPassword:          mustEnv("DB_PASSWORD"),
		DBName:              mustEnv("DB_NAME"),
	}
	cfg.DSN = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	return cfg
}

func mustEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		logger.Log.Fatal().Str("key", key).Msg("[CONFIG] Required environment variable is not set")
	}
	return value
}
