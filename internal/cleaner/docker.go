package cleaner

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/moby/moby/client"
)

// workspaceVolumePrefix 是 woodpecker docker backend 给 pipeline 工作区卷起的前缀，
// pipeline 被取消或 agent 异常退出时这些卷不会被回收，只能靠名字识别。
const workspaceVolumePrefix = "wp_"

func (c *Cleaner) cleanupDocker(ctx context.Context, now time.Time) error {
	if c.docker == nil {
		return nil
	}

	var errs []error
	errs = append(errs, c.removeWorkspaceVolumes(ctx))
	errs = append(errs, c.pruneImages(ctx, now))

	return errors.Join(errs...)
}

func (c *Cleaner) removeWorkspaceVolumes(ctx context.Context) error {
	res, err := c.docker.VolumeList(ctx, client.VolumeListOptions{
		Filters: client.Filters{}.Add("dangling", "true"),
	})
	if err != nil {
		return fmt.Errorf("list volumes: %w", err)
	}

	var removed int
	var errs []error
	for _, v := range res.Items {
		if !strings.HasPrefix(v.Name, workspaceVolumePrefix) {
			continue
		}
		if _, err := c.docker.VolumeRemove(ctx, v.Name, client.VolumeRemoveOptions{}); err != nil {
			errs = append(errs, fmt.Errorf("remove volume %s: %w", v.Name, err))
			continue
		}
		removed++
	}

	if removed > 0 {
		c.log.Info().Int("volumes", removed).Msg("removed dangling workspace volumes")
	}
	return errors.Join(errs...)
}

func (c *Cleaner) pruneImages(ctx context.Context, now time.Time) error {
	res, err := c.docker.ImagePrune(ctx, client.ImagePruneOptions{
		// dangling=false 等价于 docker image prune -a：未被容器使用的镜像都算
		Filters: client.Filters{}.
			Add("dangling", "false").
			Add("until", now.Add(-c.cfg.ImageUntil).Format(time.RFC3339)),
	})
	if err != nil {
		return fmt.Errorf("prune images: %w", err)
	}

	if res.Report.SpaceReclaimed > 0 {
		c.log.Info().
			Int("images", len(res.Report.ImagesDeleted)).
			Uint64("reclaimed_bytes", res.Report.SpaceReclaimed).
			Msg("pruned unused images")
	}
	return nil
}
