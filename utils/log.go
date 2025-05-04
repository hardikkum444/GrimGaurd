package utils

import "log/slog"

func LogError(l1 *slog.Logger, l2 *slog.Logger, message string, err error) {
	l1.Error(message, "error", err)
	l2.Error(message, "error", err)
}

func LogWarn(l1 *slog.Logger, l2 *slog.Logger, message string, args ...any) {
	l1.Warn(message, args...)
	l2.Warn(message, args...)
}

func LogInfo(l1 *slog.Logger, l2 *slog.Logger, message string, args ...any) {
	l1.Info(message, args...)
	l2.Info(message, args...)
}

func LogInfoWithContext(l1 *slog.Logger, l2 *slog.Logger, message string, args ...any) {
	l1.Info(message, args...)
	l2.Info(message, args...)
}
