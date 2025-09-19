package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"time"
)

func (a *App) HandleInterrupt() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := a.server.Shutdown(ctx); err != nil {
		a.logger.Error("Failed to shutdown server", slog.String("error", err.Error()))
		return
	}
	a.logger.Info("Shutting down...")
	os.Exit(0)
}

func (a *App) Start() error {
	return a.server.Start(fmt.Sprintf(":%v", a.config.Api.Port))
}
