package main

import (
	"github.com/kinzaz/ad/api-gateway/internal/config"
	"github.com/kinzaz/ad/api-gateway/internal/logger"
	"github.com/kinzaz/ad/api-gateway/internal/server"
	"log"

	"os"
)

func main() {
	configPath := "config/config.yaml"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		configPath = envPath
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := logger.New(cfg)
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync()

	if err := server.Run(cfg, logger); err != nil {
		logger.Error(err.Error())
		log.Fatal("server failed")
	}
}
