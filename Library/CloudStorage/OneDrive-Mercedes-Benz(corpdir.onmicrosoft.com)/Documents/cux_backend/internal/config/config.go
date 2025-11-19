package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	HTTP struct {
		Port string
	}

	Redis struct {
		Addr     string
		Password string
		DB       int
	}

	Twitch struct {
		ClientID     string
		ClientSecret string
	}

	YouTube struct {
		ApiKey string
	}
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("failed to read config: %v", err)
	}

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		log.Fatalf("cannot unmarshal config: %v", err)
	}

	return cfg
}
