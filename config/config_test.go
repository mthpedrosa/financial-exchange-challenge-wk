package config_test

import (
	"os"
	"testing"

	"github.com/mthpedrosa/financial-exchange-challenge-wk/config"
)

func TestLoadConfig_Success(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	os.Setenv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("RABBITMQ_URL")

	cfg := config.LoadConfig()

	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/db" {
		t.Errorf("Expected DATABASE_URL to be set, got %s", cfg.DatabaseURL)
	}
	if cfg.RabbitURL != "amqp://guest:guest@localhost:5672/" {
		t.Errorf("Expected RABBITMQ_URL to be set, got %s", cfg.RabbitURL)
	}
}

func TestLoadConfig_MissingEnv(t *testing.T) {
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("RABBITMQ_URL")

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected LoadConfig to log.Fatalf (panic) on missing env vars")
		}
	}()

	config.LoadConfig()
}
