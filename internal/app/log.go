package app

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

func newLogger() zerolog.Logger {
	logger := zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    true,
	}).With().Timestamp().Logger().Level(zerolog.InfoLevel)

	// 空字符串会被 ParseLevel 解析成 NoLevel，等于静默关闭日志
	if raw := os.Getenv("LOG_LEVEL"); raw != "" {
		level, err := zerolog.ParseLevel(raw)
		if err != nil {
			logger.Warn().Err(err).Msg("invalid LOG_LEVEL, using info")
			return logger
		}
		logger = logger.Level(level)
	}
	return logger
}
