package app

import (
	"fmt"
	"log/slog"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/manifest"
	"github.com/labstack/echo/v4"
)

type App struct {
	server   *echo.Echo
	logger   *slog.Logger
	manifest *manifest.BuildInfo
	config   *config.Config
	client   *client.Client
}

func NewApp(logger *slog.Logger) *App {
	manifest := manifest.Manifest()
	fmt.Print(manifest.String())
	logger.Info("Initializing application...")
	config, err := config.LoadConfig(logger)
	if err != nil {
		logger.Error("Failed to load config", slog.String("error", err.Error()))
		panic(err)
	}
	e := echo.New()
	middlewares(e)
	client, err := client.NewClient(config, logger)
	if err != nil {
		logger.Error("Failed to initialize client", slog.String("error", err.Error()))
		panic(err)
	}
	logger.Info("Starting grader execution workers...", slog.Int("num_workers", client.GraderClient.NumWorkers))
	for i := 0; i < client.GraderClient.NumWorkers; i++ {
		go client.GraderClient.Listen()
	}
	logger.Info("Workers started and listening")
	logger.Info("App initialized")

	// Start listening for AI generation requests
	logger.Info("Setting up AI agents listeners...")
	go client.AiClient.ListenFirstRoundGeneration()
	go client.AiClient.ListenSecondRoundGeneration()
	go client.AiClient.ListenStyleSuggestionGeneration()
	logger.Info("AI agents listeners started and listening")

	return &App{
		server:   e,
		logger:   logger,
		manifest: manifest,
		config:   config,
		client:   client,
	}
}
