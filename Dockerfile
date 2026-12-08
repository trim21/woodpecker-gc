# The gc daemon talks to the Docker Engine API over a mounted socket; it needs
# no Docker CLI and no shell inside the image. It runs as root because the
# socket is root:docker 0660 on the hosts, same as the Woodpecker agent:
#
#   docker run -d --name woodpecker-gc --restart unless-stopped \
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

FROM gcr.io/distroless/static-debian13@sha256:4c2cd1dee442c9a99924a378c7c126fac8fef14771579ef567c3f2bdd7a5122a
COPY --from=build /out/woodpecker-gc /usr/local/bin/woodpecker-gc
ENTRYPOINT ["/usr/local/bin/woodpecker-gc"]
