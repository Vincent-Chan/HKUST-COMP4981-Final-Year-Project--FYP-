/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/cmd"
	_ "github.com/Khan/genqlient/generate"
)

func main() {
	cmd.Execute()
}

//go:generate go run github.com/Khan/genqlient internal/genqlient/genqlient.yaml
