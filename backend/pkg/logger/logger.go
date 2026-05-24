package logger

import (
	"blogflow/pkg/config"

	"go.uber.org/zap"
)

func New(cfg config.LogConfig) (*zap.Logger, error) {
	if cfg.Level == "debug" {
		return zap.NewDevelopment()
	}

	return zap.NewProduction()
}
