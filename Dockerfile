# Production images for Hyggr, used by compose.prod.yml. Two targets:
#   hyggr  the Go server (API under /api)
#   caddy  Caddy with the built web app, in front of the server and Synapse
# The Node, pnpm and Go versions match mise.toml; update both together.

# The web app's static build (web/dist).
FROM docker.io/library/node:26-alpine AS web
RUN npm install --global pnpm@12.17.0
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# The Go server as one static binary.
FROM docker.io/library/golang:1.27-alpine AS build-server
WORKDIR /src/server
COPY server/go.* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY server/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /hyggr ./cmd/hyggr

FROM gcr.io/distroless/static-debian12:nonroot AS hyggr
COPY --from=build-server /hyggr /hyggr
# In a container the server must listen beyond loopback; only Caddy reaches it.
ENV HYGGR_ADDR=0.0.0.0:3000
EXPOSE 3000
ENTRYPOINT ["/hyggr"]

FROM docker.io/library/caddy:2-alpine AS caddy
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=web /src/web/dist /srv
