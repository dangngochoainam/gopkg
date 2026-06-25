package mongodbhelper

import (
	"context"

	"github.com/dangngochoainam/gopkg/loghelper"
	"go.mongodb.org/mongo-driver/v2/event"
)

func newCommandMonitor(level CommandMonitorLogLevel) *event.CommandMonitor {
	switch level {
	case CommandMonitorAll:
		return &event.CommandMonitor{
			Started:   logStarted,
			Succeeded: logSucceeded,
			Failed:    logFailed,
		}
	case CommandMonitorError:
		return &event.CommandMonitor{
			Failed: logFailed,
		}
	default:
		return nil
	}
}

func logStarted(ctx context.Context, e *event.CommandStartedEvent) {
	loghelper.Logger.WithContext(ctx).Debugw("mongodb command started",
		"commandName", e.CommandName,
		"requestId", e.RequestID,
		"command", e.Command.String(),
	)
}

func logSucceeded(ctx context.Context, e *event.CommandSucceededEvent) {
	loghelper.Logger.WithContext(ctx).Debugw("mongodb command succeeded",
		"commandName", e.CommandName,
		"requestId", e.RequestID,
		"durationMs", float64(e.Duration.Milliseconds()),
	)
}

func logFailed(ctx context.Context, e *event.CommandFailedEvent) {
	loghelper.Logger.WithContext(ctx).Errorw("mongodb command failed",
		"commandName", e.CommandName,
		"requestId", e.RequestID,
		"durationMs", float64(e.Duration.Milliseconds()),
		"failure", e.Failure,
	)
}
