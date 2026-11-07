# syntax=docker/dockerfile:1
# FINDME web image (TDD §15, ADR-0016): Node builds the static site, Caddy serves it.
# Build context is the repository root: docker build -f apps/web/Dockerfile .

FROM node:26-alpine AS build
ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME:$PATH
# Node 26 no longer ships corepack; install the pnpm version pinned in package.json.
RUN npm install -g pnpm@12.18.0
WORKDIR /repo

# Manifests first so the dependency layer is cached across source changes.
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/
COPY contracts/package.json contracts/
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store \
	pnpm install --frozen-lockfile --filter @findme/web...

COPY apps/web apps/web
# Origin used for absolute canonical and Open Graph URLs in prerendered pages.
ARG FINDME_WEB_ORIGIN=http://localhost:8080
RUN FINDME_WEB_ORIGIN=$FINDME_WEB_ORIGIN pnpm --filter @findme/web build

FROM caddy:2-alpine
RUN adduser -D -H -u 10001 web && mkdir -p /data /config && chown -R web:web /data /config
COPY apps/web/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /repo/apps/web/build /srv
USER web
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
