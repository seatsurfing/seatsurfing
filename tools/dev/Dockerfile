FROM node:24-bookworm AS node
RUN apt-get update && apt-get install -y --no-install-recommends jq curl util-linux \
    && rm -rf /var/lib/apt/lists/*
ARG DEV_UID=1000
ARG DEV_GID=1000
RUN mkdir -p /home/dev /workspace/ui/node_modules /workspace/e2e/node_modules \
    && chown -R ${DEV_UID}:${DEV_GID} /home/dev /workspace
ENV HOME=/home/dev
COPY --chmod=755 tools/dev/node-entrypoint.sh /usr/local/bin/dev-node
USER ${DEV_UID}:${DEV_GID}
WORKDIR /workspace/ui
ENTRYPOINT ["dev-node"]

# Install browsers from the project's actual lockfile, avoiding a second version pin.
FROM node AS browser
USER root
ENV PLAYWRIGHT_BROWSERS_PATH=/opt/playwright-browsers
COPY e2e/package.json e2e/package-lock.json /opt/playwright/
RUN export npm_config_cache=/tmp/npm-cache && cd /opt/playwright && npm ci \
    && npx playwright install --with-deps chromium webkit \
    && rm -rf /var/lib/apt/lists/* /opt/playwright/node_modules /tmp/npm-cache
USER ${DEV_UID}:${DEV_GID}
WORKDIR /workspace/e2e

FROM golang:1.27-bookworm AS go
RUN apt-get update && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/*
# Development-only watcher; keep application modules and production images unchanged.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOBIN=/usr/local/bin go install github.com/air-verse/air@v1.67.6
ARG DEV_UID=1000
ARG DEV_GID=1000
RUN mkdir -p /home/dev && chown ${DEV_UID}:${DEV_GID} /home/dev
ENV HOME=/home/dev GOPATH=/home/dev/go GOCACHE=/home/dev/.cache/go-build GOFLAGS=-modcacherw
USER ${DEV_UID}:${DEV_GID}
WORKDIR /workspace/server
CMD ["air", "-c", "/workspace/tools/dev/air.toml"]
