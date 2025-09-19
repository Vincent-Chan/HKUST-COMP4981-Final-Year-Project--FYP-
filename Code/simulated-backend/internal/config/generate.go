package config

import (
	"context"
	"log/slog"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/random"
)

type Credentials struct {
	PostgresPassword  string
	HasuraAdminSecret string
	MinioAccessKey    string
	MinioSecretKey    string
}

func GenerateSimulationConfigToViper(ctx context.Context, logger *slog.Logger) (Credentials, error) {
	creds := Credentials{}
	var err error
	creds.PostgresPassword, err = random.Password(16)
	if err != nil {
		logger.Error("Failed to generate random root user password for postgres", slog.String("error", err.Error()))
		return creds, err
	}
	logger.Info("Generated ephemeral root user password for postgres")

	creds.HasuraAdminSecret, err = random.Password(16)
	if err != nil {
		logger.Error("Failed to generate random admin secret for hasura", slog.String("error", err.Error()))
		return creds, err
	}
	logger.Info("Generated ephemeral admin secret for hasura")

	creds.MinioAccessKey, err = random.Password(16)
	if err != nil {
		logger.Error("Failed to generate random access key for minio", slog.String("error", err.Error()))
		return creds, err
	}
	logger.Info("Generated ephemeral access key for minio")

	creds.MinioSecretKey, err = random.Password(16)
	if err != nil {
		logger.Error("Failed to generate random secret key for minio", slog.String("error", err.Error()))
		return creds, err
	}
	logger.Info("Generated ephemeral secret key for minio")

	return creds, nil
}
