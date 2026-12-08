package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/trim21/woodpecker-gc/internal/cleaner"
)

func Main() int {
	logger := newLogger()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig()
	if err != nil {
		logger.Error().Err(err).Msg("load config")
		return 1
	}

	logger = logger.With().Str("server", cfg.Server).Logger()
	logger.Info().
		Dur("interval", cfg.Interval).
		Dur("pipeline_older_than", cfg.PipelineOlderThan).
		Int("pipeline_keep_min", cfg.PipelineKeepMin).
		Dur("image_until", cfg.ImageUntil).
		Msg("starting woodpecker gc daemon")

	c := cleaner.New(cfg, logger)

	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		logger.Info().Msg("gc run started")
		start := time.Now()
		c.RunOnce(ctx)
		logger.Info().Dur("elapsed", time.Since(start)).Msg("gc run finished")

		select {
		case <-ctx.Done():
			logger.Info().Msg("shutting down")
			return 0
		case <-ticker.C:
		}
	}
}
