package cleaner

import (
	"context"
	"net/http"
	"time"

	"github.com/moby/moby/client"
	"github.com/rs/zerolog"
	"go.woodpecker-ci.org/woodpecker/v3/woodpecker-go/woodpecker"
)

type Config struct {
	Server            string
	Token             string
	PipelineOlderThan time.Duration
	PipelineKeepMin   int
	ImageUntil        time.Duration
	Interval          time.Duration
}

type Cleaner struct {
	cfg    Config
	log    zerolog.Logger
	wp     woodpecker.Client
	docker *client.Client
}

func New(cfg Config, log zerolog.Logger) *Cleaner {
	httpClient := &http.Client{
		Timeout: 2 * time.Minute,
		Transport: &bearerTransport{
			base:  http.DefaultTransport,
			token: cfg.Token,
		},
	}

	dockerCli, err := client.New(client.FromEnv)
	if err != nil {
		log.Warn().Err(err).Msg("docker client unavailable, docker cleanup will be skipped")
		dockerCli = nil
	}

	return &Cleaner{
		cfg:    cfg,
		log:    log,
		wp:     woodpecker.NewClient(cfg.Server, httpClient),
		docker: dockerCli,
	}
}

// RunOnce 执行一轮清理，单轮内的错误只记录日志，不中断 daemon。
func (c *Cleaner) RunOnce(ctx context.Context) {
	now := time.Now()

	if err := c.purgePipelines(ctx, now); err != nil {
		c.log.Error().Err(err).Msg("purge pipelines")
	}
	if err := c.cleanupDocker(ctx, now); err != nil {
		c.log.Error().Err(err).Msg("cleanup docker")
	}
}

type bearerTransport struct {
	base  http.RoundTripper
	token string
}

func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}
