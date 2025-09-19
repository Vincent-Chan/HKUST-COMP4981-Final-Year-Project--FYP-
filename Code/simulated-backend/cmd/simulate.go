/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/setup"
	"github.com/spf13/cobra"
)

// simulateCmd represents the simulate command
var simulateCmd = &cobra.Command{
	Use:   "simulate",
	Short: "Run the backend services in locally",
	Long:  `Simulate the backend services locally.`,
	Run: func(cmd *cobra.Command, args []string) {
		logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
		err := config.CreateBackup(logger)
		defer config.RestoreBackup(logger)
		if err != nil {
			logger.Error("Error in creating backup", slog.String("error", err.Error()))
			panic(err)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
		defer stop()
		if err := setup.ComposeStack(ctx, logger); err != nil {
			if !errors.Is(err, context.Canceled) {
				logger.Error("Error in setting up stack", slog.String("error", err.Error()))
				panic(err)
			}
			logger.Info("Simulated ended successfully")
		}
	},
}

func init() {
	rootCmd.AddCommand(simulateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// simulateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// simulateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
