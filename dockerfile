FROM golang:1.26-alpine AS build

WORKDIR /docs-service

COPY go.mod go.sum ./
COPY cmd/app/*.go ./cmd/app/
COPY --exclude=**/*.yaml internal/ ./internal/
COPY pkg/ ./pkg/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /app ./cmd/app

FROM alpine:3.23 AS app

RUN apk add --no-cache yq-go

WORKDIR /srv

COPY --from=build /app /app
COPY migrations/ ./migrations/

ENTRYPOINT ["/app"]
