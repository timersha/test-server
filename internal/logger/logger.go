package logger

import (
	"context"

	m "github.com/go-chi/chi/v5/middleware"
	logrus "github.com/sirupsen/logrus"
)

func getLoggerWithContext(ctx context.Context) *logrus.Entry {
	if ctx != nil {
		if reqID := m.GetReqID(ctx); reqID != "" {
			return logrus.WithField("request_id", reqID)
		}
	}
	return logrus.NewEntry(logrus.StandardLogger())
}

func Infof(ctx context.Context, format string, args ...any) {
	logrus.Infof(format, args...)
}

func Error(ctx context.Context, args ...any) {
	logrus.Error(args...)
}

func Fatalf(ctx context.Context, format string, args ...interface{}) {
	logrus.Fatalf(format, args...)
}
