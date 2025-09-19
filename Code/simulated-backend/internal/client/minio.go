package client

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/minio/minio-go"
)

func initMinioClient(minioConfig config.MinioConfig) (*minio.Client, error) {
	minioClient, err := minio.New(minioConfig.Endpoint, minioConfig.AccessKey, minioConfig.SecretKey, false)
	if err != nil {
		return nil, err
	}

	return minioClient, nil
}
