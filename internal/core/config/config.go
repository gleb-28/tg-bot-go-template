package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type AppConfig struct {
	TgBotToken     string `env:"TG_BOT_TOKEN" env-required:"true"`
	LoggerBotToken string `env:"LOGGER_BOT_TOKEN"`
	ActivationKey  string `env:"ACTIVATION_KEY" env-required:"true"`
	AdminID        int64  `env:"ADMIN_ID"`
	IsDebug        bool   `env:"IS_DEBUG" env-default:"false"`
	Database       DatabaseConfig
}

type DatabaseConfig struct {
	FileName string `env:"DB_FILE_NAME" env-default:"./data/bot.db"`
}

func MustConfig() *AppConfig {
	cfg := &AppConfig{}

	if os.Getenv("IS_DOCKERIZED") != "true" {
		if err := cleanenv.ReadConfig(".env", cfg); err != nil {
			log.Fatal("Error loading .env file (might be missing in non-dockerized env): ", err.Error())
		}
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		log.Fatal("Error reading environment variables: ", err.Error())
	}

	return cfg
}
