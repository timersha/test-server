package logger

import (
	"context"

	logrus "github.com/sirupsen/logrus"
)

func Infof(ctx context.Context, format string, args ...any) {
	logrus.Infof(format, args...)
}

func Error(ctx context.Context, args ...any) {
	logrus.Error(args...)
}

func Fatalf(ctx context.Context, format string, args ...interface{}) {
	logrus.Fatalf(format, args...)
}
