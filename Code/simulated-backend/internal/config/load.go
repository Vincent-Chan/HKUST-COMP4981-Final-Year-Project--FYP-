package config

import (
	"log/slog"

	"github.com/spf13/viper"
)

func LoadConfig(logger *slog.Logger) (*Config, error) {
	logger.Info("Loading config file...")
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		if logger != nil {
			logger.Error("Load config file error: ", slog.String("error", err.Error()))
		}
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		if logger != nil {
			logger.Error("Unmarshal config error: ", slog.String("error", err.Error()))
		}
		return nil, err
	}

	return &config, nil

}
