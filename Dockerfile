# The gc daemon talks to the Docker Engine API over a mounted socket; it needs
# no Docker CLI inside the image. Run it with the socket and its group, e.g.
#
#   docker run -d --name woodpecker-gc \
#     --group-add "$(stat -c %g /var/run/docker.sock)" \
#     -v /var/run/docker.sock:/var/run/docker.sock \
#     -e WOODPECKER_SERVER=https://ci.example.com \
#     -e WOODPECKER_TOKEN=... \
#     ghcr.io/trim21/woodpecker-gc:master

FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/woodpecker-gc .

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app
COPY --from=build /out/woodpecker-gc /usr/local/bin/woodpecker-gc
USER app
ENTRYPOINT ["woodpecker-gc"]
