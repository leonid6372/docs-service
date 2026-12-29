FROM golang:1.26-alpine AS build

WORKDIR /docs-service

RUN go install github.com/swaggo/swag/cmd/swag@v1.16.6

COPY ./ ./

RUN go generate ./internal/http/handlers
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ./app cmd/app/main.go

FROM alpine:3.23 AS app

COPY --from=build /docs-service/app ./
COPY --from=build /docs-service/internal/config/config.yaml ./config.yaml
COPY --from=build /docs-service/migrations/ ./migrations/

ENTRYPOINT ["/app"]
