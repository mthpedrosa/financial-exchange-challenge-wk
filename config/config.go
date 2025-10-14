package config

import (
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string `mapstructure:"DATABASE_URL" validate:"required"`
	RabbitURL   string `mapstructure:"RABBITMQ_URL"   validate:"required"`
}

func LoadConfig() Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, reading environment variables.")
	}

	// load config
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RabbitURL:   os.Getenv("RABBITMQ_URL"),
	}

	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		log.Fatalf("Error: Invalid configuration. %v", err)
	}

	log.Println("Configuration loaded successfully.")
	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
