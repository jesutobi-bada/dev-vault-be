package logger

import (
	"log/slog"
	"os"
	"sync"
)

var (
	log  *slog.Logger
	once sync.Once
)

// Init initializes the global logger
func Init() {
	once.Do(func() {
		// Default to JSON handler for structured logging
		handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
		log = slog.New(handler)
		slog.SetDefault(log)
	})
}

// Info logs at the info level
func Info(message string, args ...any) {
	slog.Info(message, args...)
}

// Error logs at the error level
func Error(message string, err error, args ...any) {
	if err != nil {
		args = append(args, slog.Any("error", err))
	}
	slog.Error(message, args...)
}

// Warn logs at the warning level
func Warn(message string, args ...any) {
	slog.Warn(message, args...)
}

// Debug logs at the debug level
func Debug(message string, args ...any) {
	slog.Debug(message, args...)
}
