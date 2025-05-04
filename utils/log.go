package utils

import "log/slog"

func Log_error(l1 *slog.Logger, l2 *slog.Logger, message string, err error) {
	l1.Error("Error accessing the database object", "error", err)
	l2.Error("Error accessing the database object", "error", err)
}

func Log_info(l1 *slog.Logger, l2 *slog.Logger, message string) {
	l1.Info("Successfully connected to DB!")
	l2.Info("Successfully connected to DB!")
}

func Log_info_with_context(l1 *slog.Logger, l2 *slog.Logger, message string, args ...any) {
	l1.Info(message, args...)
	l2.Info(message, args...)
}
