// internal/logger/logger.go
package logger

import (
	"github.com/kinzaz/ad/api-gateway/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newLogger(levelStr string) (*zap.Logger, error) {
	var level zapcore.Level
	switch levelStr {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	default:
		level = zap.InfoLevel
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(level)
	return cfg.Build()
}

// New создаёт и возвращает логгер. Вызывающий код обязан вызвать logger.Sync() при завершении.
func New(cfg *config.Config) (*zap.Logger, error) {
	return newLogger(cfg.Logging.Level)
}
