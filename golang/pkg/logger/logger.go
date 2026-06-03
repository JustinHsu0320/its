package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

// New creates a structured zerolog logger.
// In production, it outputs JSON; in development, it outputs console-friendly format.
//
// 規範對照：AGENT_SKILL_BACKEND.md §10.1 結構化日誌。
func New(env string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	if env == "production" {
		return zerolog.New(os.Stdout).With().
			Timestamp().
			Caller().
			Str("service", "its").
			Logger()
	}

	return zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}).With().
		Timestamp().
		Caller().
		Logger()
}
