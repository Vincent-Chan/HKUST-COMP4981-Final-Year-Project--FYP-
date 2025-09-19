package config

import (
	"errors"
	"log/slog"
	"os"
)

func CreateBackup(logger *slog.Logger) error {
	_, err := os.Stat("config.yml")
	logger.Info("Checking for config file presence...")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// Error
		return err
	} else if err == nil {
		// Found
		logger.Info("Existing config file found, searching for backup file...")
		_, err = os.Stat("config.yml.bak")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			// Error
			return err
		} else if err == nil {
			// Found
			logger.Info("Backup config file found, no need to create a new backup...")
			// Remove the the existing config
			err = os.Remove("config.yml")
			if err != nil {
				return err
			}
			return nil
		}
		// Not found
		logger.Info("No existing backup found, creating a backup of the config file...")
		err = os.Rename("config.yml", "config.yml.bak")
		if err != nil {
			return err
		}
		return nil
	} else {
		// Not found
		logger.Info("No existing config file found, no need to create a backup...")
		return nil
	}
}

func RestoreBackup(logger *slog.Logger) error {
	_, err := os.Stat("config.yml.bak")
	logger.Info("Checking for config backup presence...")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// Error
		logger.Error("Error occured when looking for backup config file.", slog.String("error", err.Error()))
		return err
	} else if err == nil {
		// Found
		err = os.Rename("config.yml.bak", "config.yml")
		logger.Info("Backup config found, restoring original config file...")
		if err != nil {
			return err
		}
	} else {
		// Not found
		logger.Info("No backup found, proceed to exit...")
	}

	return nil
}
