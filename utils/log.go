// Package utils berisi fungsi bantu tanpa ketergantungan pada framework.
package utils

import (
	"log/slog"
	"os"
	"strings"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// InitLogger mengatur level log: debug | info | warn | error.
func InitLogger(level string) {
	var l slog.Level
	_ = l.UnmarshalText([]byte(level))
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

// Log menulis satu baris log. level: trace, info, warn, error (sama dengan pemakaian di kantor).
func Log(level, title, message string) {
	switch strings.ToLower(level) {
	case "error":
		logger.Error(title, "message", message)
	case "warn":
		logger.Warn(title, "message", message)
	case "trace", "debug":
		logger.Debug(title, "message", message)
	default:
		logger.Info(title, "message", message)
	}
}
