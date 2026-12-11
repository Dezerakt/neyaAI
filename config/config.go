package config

import (
	"log"

	"github.com/spf13/viper"
)

type (
	Config struct {
		Main
		Agent
	}

	Main struct {
		ModelAPI  string `mapstructure:"model_api"`
		ModelName string `mapstructure:"model_name"`
	}

	Agent struct {
		Name        string `mapstructure:"name"`
		Description string `mapstructure:"description"`
	}

	Personality struct {
	}
)

func NewConfig() *Config {
	viper.SetConfigName("config")

	viper.AddConfigPath("/etc/appname/")
	viper.AddConfigPath("$HOME/.appname")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal(err)
	}

	cfg := Config{}
	if err = viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("unable to decode into config struct, %v", err)
	}

	return &cfg
}
