# build bin container
FROM golang:1.26.4 AS build

WORKDIR /docs-service

COPY ./ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ./app cmd/app/main.go

# build container
FROM alpine:latest

COPY --from=build /docs-service/app ./
COPY --from=build /docs-service/internal/config/config.yaml ./config.yaml
COPY --from=build /docs-service/migrations/ ./migrations/

ENTRYPOINT ["/app"]