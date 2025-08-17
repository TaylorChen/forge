package logx

import (
	"go.uber.org/zap"
)

var logger *zap.Logger

// Init initializes a global zap logger.
func Init(env string) error {
	var err error
	if env == "prod" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}
	return err
}

func L() *zap.Logger {
	if logger == nil {
		// Fallback to a no-op logger to avoid nil panics.
		logger = zap.NewNop()
	}
	return logger
}
