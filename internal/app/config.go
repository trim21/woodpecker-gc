package app

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/trim21/woodpecker-gc/internal/cleaner"
)

func loadConfig() (cleaner.Config, error) {
	var cfg cleaner.Config
	var err error

	cfg.Server = os.Getenv("WOODPECKER_SERVER")
	if cfg.Server == "" {
		return cfg, fmt.Errorf("WOODPECKER_SERVER is required")
	}

	cfg.Token = os.Getenv("WOODPECKER_TOKEN")
	if cfg.Token == "" {
		return cfg, fmt.Errorf("WOODPECKER_TOKEN is required")
	}

	// 沿用 woodpecker-prune.env 的变量名，默认值和原脚本保持一致
	if cfg.PipelineOlderThan, err = envDuration("WP_PURGE_OLDER_THAN", 720*time.Hour); err != nil {
		return cfg, err
	}
	if cfg.ImageUntil, err = envDuration("WP_IMAGE_UNTIL", 720*time.Hour); err != nil {
		return cfg, err
	}
	if cfg.Interval, err = envDuration("WP_GC_INTERVAL", 24*time.Hour); err != nil {
		return cfg, err
	}
	if cfg.PipelineKeepMin, err = envInt("WP_PURGE_KEEP_MIN", 20); err != nil {
		return cfg, err
	}
	if cfg.Interval <= 0 {
		return cfg, fmt.Errorf("WP_GC_INTERVAL must be positive")
	}
	if cfg.PipelineKeepMin < 0 {
		return cfg, fmt.Errorf("WP_PURGE_KEEP_MIN must not be negative")
	}

	return cfg, nil
}

func envDuration(key string, def time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return d, nil
}

func envInt(key string, def int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return n, nil
}
