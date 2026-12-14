package metrics

import (
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Fields map[string]interface{} 

type Logger struct {
	zap *zap.SugaredLogger
}

func NewLog(logLevel, logFormat string) (*Logger, error) {
    if logLevel == "" {
        return nil, fmt.Errorf("log level cannot be empty")
    }
    if logFormat == "" {
        return nil, fmt.Errorf("log format cannot be empty")
    }
    atomicLevel, err := zap.ParseAtomicLevel(logLevel)
    if err != nil {
        return nil, fmt.Errorf("failed to parse log level '%s': %w", logLevel, err)
    }
    baseConfig := zap.NewProductionConfig()
    baseConfig.Level = atomicLevel
    if !isValidLogFormat(logFormat) {
        return nil, fmt.Errorf("invalid log format '%s', must be 'json' or 'console'", logFormat)
    }
    baseConfig.Encoding = logFormat
    baseConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    baseConfig.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
}
