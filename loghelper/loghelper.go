package loghelper

import (
	"context"

	"github.com/dangngochoainam/gopkg/commonhelper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type logger struct {
	*zap.SugaredLogger
}

var Logger *logger = &logger{}

func getLevel(env string) zapcore.Level {
	switch env {
	case "dev":
		return zapcore.DebugLevel
	case "prod":
		return zapcore.InfoLevel
	}
	return zap.InfoLevel
}

func InitZapLogger(env string, appName string) error {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:      "timestamp",
		EncodeTime:   zapcore.ISO8601TimeEncoder,
		LevelKey:     "level",
		EncodeLevel:  zapcore.CapitalLevelEncoder,
		CallerKey:    "caller",
		EncodeCaller: zapcore.FullCallerEncoder,
		MessageKey:   "message",
		NameKey:      "app",
		EncodeName:   zapcore.FullNameEncoder,
	}
	level := getLevel(env)

	config := zap.Config{
		Level:             zap.NewAtomicLevelAt(level),
		EncoderConfig:     encoderConfig,
		Encoding:          "json",
		DisableCaller:     false,
		DisableStacktrace: false,
		Sampling:          nil,
		OutputPaths: []string{
			"stderr",
		},
		ErrorOutputPaths: []string{
			"stderr",
		},
	}

	baseLogger, err := config.Build()
	if err != nil {
		return err
	}

	baseLogger = baseLogger.Named(appName)
	Logger = &logger{
		SugaredLogger: baseLogger.Sugar(),
	}

	return nil
}

func (l *logger) WithContext(ctx context.Context) *zap.SugaredLogger {
	return l.With("traceId", getTraceIdFromContext(ctx))
}

func getTraceIdFromContext(ctx context.Context) any {
	return ctx.Value(commonhelper.TRACE_ID)
}
