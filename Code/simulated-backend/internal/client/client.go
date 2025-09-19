package client

import (
	"log/slog"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/Khan/genqlient/graphql"
	"github.com/minio/minio-go"
)

type Client struct {
	GraphqlClient graphql.Client
	MinioClient   *minio.Client
	GraderClient  *GraderExecClient
	AiClient      *AiClient
}

func NewClient(config *config.Config, logger *slog.Logger) (*Client, error) {
	graphqlClient := initGraphqlClient(config.Hasura)
	minioClient, err := initMinioClient(config.Minio)
	if err != nil {
		return nil, err
	}
	graderClient := initGraderExecClient(config.Grader, &graphqlClient, minioClient, nil)
	aIClient := initAIClient(config.AI, graphqlClient, minioClient, graderClient, logger)
	graderClient.ai = aIClient

	return &Client{
		GraphqlClient: graphqlClient,
		MinioClient:   minioClient,
		GraderClient:  graderClient,
		AiClient:      aIClient,
	}, nil
}
