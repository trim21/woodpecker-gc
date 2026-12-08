# woodpecker-gc

A background garbage collector for [Woodpecker CI](https://woodpecker-ci.org/): it prunes old
pipelines on the server and the Docker leftovers of its agents.

It replaces a shell script driven by a systemd timer, which had to shell out to
`docker run woodpeckerci/woodpecker-cli` and the `docker` CLI. This daemon speaks to the Woodpecker
API and the Docker Engine API directly, runs its own schedule, and needs neither the Woodpecker CLI
container nor a Docker CLI in the image.

## What it does

Every run, for each repository known to the Woodpecker server:

- deletes pipelines older than `WP_PURGE_OLDER_THAN`, always keeping the newest
  `WP_PURGE_KEEP_MIN` pipelines (same semantics as `woodpecker pipeline purge`). Pipelines the server
  refuses to delete — still running, answers `422` — are logged and retried on the next run.

On the Docker host it is pointed at:

- removes dangling `wp_*` workspace volumes. The Docker backend never reclaims them when a pipeline
  is cancelled or an agent dies, so they are identified by the volume name prefix.
- prunes images older than `WP_IMAGE_UNTIL` that no container uses, i.e.
  `docker image prune -a --filter until=<...>`.

Docker cleanup failures are logged and do not stop the pipeline purge, and vice versa.

## Schedule

A run happens immediately at startup, then every `WP_GC_INTERVAL`. Each run is independent: errors
are logged and the next run starts on schedule. `SIGINT`/`SIGTERM` stop the daemon after the current
run finishes.

## Configuration

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `WOODPECKER_SERVER` | yes | | Woodpecker server URL, e.g. `https://ci.example.com` |
| `WOODPECKER_TOKEN` | yes | | Personal access token of an admin user; purging every repository requires admin rights |
| `WP_PURGE_OLDER_THAN` | no | `720h` | Delete pipelines older than this |
| `WP_PURGE_KEEP_MIN` | no | `20` | Pipelines always kept per repository, regardless of age; `0` keeps none |
| `WP_IMAGE_UNTIL` | no | `720h` | Only prune images older than this |
| `WP_GC_INTERVAL` | no | `24h` | Time between runs |
| `LOG_LEVEL` | no | `info` | `trace`, `debug`, `info`, `warn`, `error` |

## Usage

Images are published by GitHub Actions on every push to `master`:
`ghcr.io/trim21/woodpecker-gc:master`.

The daemon must reach the same Docker daemon as the Woodpecker agents — that is where the workspace
volumes and images live — so mount the socket. Like the agent, it runs as root, because the socket is
`root:docker 0660` on the hosts:

```sh
docker run -d --name woodpecker-gc --restart unless-stopped \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -e WOODPECKER_SERVER=https://ci.example.com \
  -e WOODPECKER_TOKEN=... \
  ghcr.io/trim21/woodpecker-gc:master
```

To run it unprivileged instead, add `--group-add "$(stat -c %g /var/run/docker.sock)"` and
`--user 65532` (the `nonroot` user of the distroless base image).

Running it outside Docker works too (the binary is statically linked); point it at the daemon with
`DOCKER_HOST` if the socket is not at the default location.

## Development

```sh
go build ./...
go vet ./...
golangci-lint run
```

`Dockerfile` builds the binary inside the image, `Dockerfile.prebuilt` only assembles the runtime
layer around a binary in `dist/linux-<arch>/woodpecker-gc` and is what CI uses.
