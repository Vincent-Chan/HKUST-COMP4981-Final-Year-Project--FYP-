package config

import (
	"log/slog"

	"github.com/spf13/viper"
)

func SaveConfigFromViper(logger *slog.Logger) error {
	logger.Info("Saving config file...")
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath(".")

	err := viper.SafeWriteConfig()
	if err != nil {
		logger.Error("Error in saving config file", slog.String("error", err.Error()))
		return err
	}
	logger.Info("Config file saved successfully")
	return nil
}
