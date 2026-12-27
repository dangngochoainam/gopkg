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

// InitZapLogger sets the package Logger. level is a zap level name: debug, info,
// warn or error.
func InitZapLogger(level string, appName string) error {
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
	zapLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		return err
	}

	config := zap.Config{
		Level:             zap.NewAtomicLevelAt(zapLevel),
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
