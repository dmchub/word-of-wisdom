package app

import (
	"context"

	"word-of-wisdom/config"
	"word-of-wisdom/internal/usecase"
	"word-of-wisdom/pkg/logger/zap"
	"word-of-wisdom/pkg/pow/hashcash"
	"word-of-wisdom/utils"
)

const (
	ErrPowClientInit = "failed to initialize pow"
	ErrRunClient     = "failed client run"
)

// RunClient starts client application
func RunClient(ctx context.Context, cfg *config.ClientConfig) {
	loggerProvider := zap.NewZapLogger(cfg.Logger)
	loggerProvider.InitLogger(utils.ApplicationClientName)

	powProvider, err := hashcash.NewPOW(cfg.Pow.Complexity)
	if err != nil {
		utils.FatalApplication(ErrPowClientInit, err)
	}

	client := usecase.NewClient(cfg, loggerProvider, powProvider)

	if err = client.Start(ctx, cfg.RequestCount); err != nil {
		utils.FatalApplication(ErrRunClient, err)
	}
}
