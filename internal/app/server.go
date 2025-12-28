package app

import (
	"context"

	"word-of-wisdom/config"
	"word-of-wisdom/internal/repository"
	"word-of-wisdom/internal/usecase"
	"word-of-wisdom/pkg/logger/zap"
	"word-of-wisdom/pkg/pow/hashcash"
	"word-of-wisdom/utils"
)

const (
	ErrPowInit   = "failed to initialize pow"
	ErrRunServer = "failed server run"
)

// RunServer started server application
func RunServer(ctx context.Context, cfg *config.ServerConfig) {
	loggerProvider := zap.NewZapLogger(cfg.Logger)
	loggerProvider.InitLogger(utils.ApplicationServerName)

	powProvider, err := hashcash.NewPOW(cfg.Pow.Complexity)
	if err != nil {
		utils.FatalApplication(ErrPowInit, err)
	}

	repo := repository.NewRepositories()
	server := usecase.NewServer(cfg, loggerProvider, powProvider, repo)

	if err = server.Run(ctx); err != nil {
		utils.FatalApplication(ErrRunServer, err)
	}
}
