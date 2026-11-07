# syntax=docker/dockerfile:1
# FINDME chat service. Build context: repository root (TDD §15).

FROM golang:1.27.3 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath

# Module files first, so dependency downloads are cached.
COPY go.work go.work.sum ./
COPY packages/go-kit/go.mod packages/go-kit/go.sum packages/go-kit/
COPY packages/contracts-go/go.mod packages/contracts-go/go.sum packages/contracts-go/
COPY services/admin/go.mod services/admin/go.sum services/admin/
COPY services/ai/go.mod services/ai/go.sum services/ai/
COPY services/auth/go.mod services/auth/go.sum services/auth/
COPY services/chat/go.mod services/chat/go.sum services/chat/
COPY services/job/go.mod services/job/go.sum services/job/
COPY services/notification/go.mod services/notification/go.sum services/notification/
COPY services/payment/go.mod services/payment/go.sum services/payment/
COPY services/user/go.mod services/user/go.sum services/user/
RUN --mount=type=cache,target=/go/pkg/mod cd services/chat && go mod download

COPY packages/ packages/
COPY services/chat/ services/chat/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags="-s -w" -o /out/chat ./services/chat/cmd/chat

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/chat /chat
USER nonroot:nonroot
EXPOSE 8004
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=5 CMD ["/chat", "healthcheck"]
ENTRYPOINT ["/chat"]
CMD ["serve"]
