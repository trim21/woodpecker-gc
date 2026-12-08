package cleaner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.woodpecker-ci.org/woodpecker/v3/woodpecker-go/woodpecker"
)

// pipelinesPerPage 与 woodpecker 服务端默认分页大小一致。
const pipelinesPerPage = 50

func (c *Cleaner) purgePipelines(ctx context.Context, now time.Time) error {
	repos, err := c.wp.RepoList(woodpecker.RepoListOptions{All: true})
	if err != nil {
		return fmt.Errorf("list repos: %w", err)
	}
	// /api/user/repos?all=true 会把 forge 上存在、但没在 woodpecker 启用的仓库也列出来，
	// 这些条目没有 DB id（JSON 里省略，解出来是 0），也没有 pipeline
	var registered, unregistered int
	for _, repo := range repos {
		if repo.ID == 0 {
			unregistered++
			continue
		}
		registered++
	}
	c.log.Info().Int("repos", registered).Int("unregistered", unregistered).Msg("listed repos to purge")

	var errs []error
	for _, repo := range repos {
		if repo.ID == 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		if err := c.purgeRepo(repo, now); err != nil {
			errs = append(errs, fmt.Errorf("repo %s: %w", repo.FullName, err))
		}
	}
	return errors.Join(errs...)
}

func (c *Cleaner) purgeRepo(repo *woodpecker.Repo, now time.Time) error {
	keep := make(map[int64]struct{})
	if c.cfg.PipelineKeepMin > 0 {
		latest, err := listPipelines(c.wp, repo.ID, woodpecker.PipelineListOptions{}, c.cfg.PipelineKeepMin)
		if err != nil {
			return fmt.Errorf("list pipelines to keep: %w", err)
		}
		for _, p := range latest {
			keep[p.Number] = struct{}{}
		}
	}

	old, err := listPipelines(c.wp, repo.ID, woodpecker.PipelineListOptions{
		Before: now.Add(-c.cfg.PipelineOlderThan),
	}, -1)
	if err != nil {
		return fmt.Errorf("list old pipelines: %w", err)
	}

	// 服务端按 pipeline number 倒序返回，keep 里是最新的一批，这里跳过以免删掉要保留的
	var deleted, skipped int
	for _, p := range old {
		if _, ok := keep[p.Number]; ok {
			continue
		}

		if err := c.wp.PipelineDelete(repo.ID, p.Number); err != nil {
			var clientErr *woodpecker.ClientError
			// 未结束的 pipeline 服务端返回 422，保留到下一轮再删
			if errors.As(err, &clientErr) && clientErr.StatusCode == http.StatusUnprocessableEntity {
				c.log.Warn().
					Str("repo", repo.FullName).
					Int64("pipeline", p.Number).
					Str("status", p.Status).
					Msg("pipeline is not deletable yet, skipped")
				skipped++
				continue
			}
			return fmt.Errorf("delete pipeline %d: %w", p.Number, err)
		}
		deleted++
	}

	if deleted > 0 || skipped > 0 {
		c.log.Info().
			Str("repo", repo.FullName).
			Int("deleted", deleted).
			Int("skipped", skipped).
			Msg("purged pipelines")
	}
	return nil
}

// listPipelines 分页拉取 pipeline，limit 小于等于 0 表示取全量。
func listPipelines(cli woodpecker.Client, repoID int64, opt woodpecker.PipelineListOptions, limit int) ([]*woodpecker.Pipeline, error) {
	var out []*woodpecker.Pipeline
	for page := 1; ; page++ {
		opt.ListOptions = woodpecker.ListOptions{Page: page, PerPage: pipelinesPerPage}
		batch, err := cli.PipelineList(repoID, opt)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)

		if limit > 0 && len(out) >= limit {
			return out[:limit], nil
		}
		if len(batch) < pipelinesPerPage {
			return out, nil
		}
	}
}
