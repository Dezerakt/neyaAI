package config

import (
	"fmt"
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
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	cfg := Config{}
	if err = viper.Unmarshal(&cfg); err != nil {
		panic(err)
	}

	fmt.Println(cfg)
	return &cfg
}
