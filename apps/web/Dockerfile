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
# Only the web package's own dependencies: the build uses the committed schema.d.ts, so the
# contracts toolchain (buf, Redocly) is not needed here.
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store \
	pnpm install --frozen-lockfile --filter @findme/web

COPY apps/web apps/web
# Origin for absolute canonical and Open Graph URLs in prerendered pages. Required, so an
# image never ships URLs for the wrong host; compose passes the dev value.
ARG FINDME_WEB_ORIGIN
# Optional: OAuth providers the web shows buttons for (for example google,linkedin).
ARG VITE_FINDME_OAUTH_PROVIDERS=""
ENV VITE_FINDME_OAUTH_PROVIDERS=$VITE_FINDME_OAUTH_PROVIDERS
# Object storage origin browsers reach; the Content Security Policy allows only it for
# presigned uploads and media (ADR-0034). Required, like the origin: a wrong value blocks every
# upload and video in the browser; compose passes the dev value.
ARG FINDME_S3_PUBLIC_ENDPOINT
RUN test -n "$FINDME_WEB_ORIGIN" || { echo 'build arg FINDME_WEB_ORIGIN is required' >&2; exit 1; }; \
	test -n "$FINDME_S3_PUBLIC_ENDPOINT" || { echo 'build arg FINDME_S3_PUBLIC_ENDPOINT is required' >&2; exit 1; }; \
	FINDME_WEB_ORIGIN=$FINDME_WEB_ORIGIN FINDME_S3_PUBLIC_ENDPOINT=$FINDME_S3_PUBLIC_ENDPOINT \
	pnpm --filter @findme/web build

FROM caddy:2-alpine
# The caddy tag can lag the Alpine package repository. Upgrade the base packages in the image
# so it does not ship the OpenSSL and BusyBox advisories the security gate fails on (ADR-0034).
RUN apk upgrade --no-cache && \
	adduser -D -H -u 10001 web && mkdir -p /data /config && chown -R web:web /data /config
COPY apps/web/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /repo/apps/web/build /srv
USER web
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
