# docs-service

A Go stateless service for storing files and JSON documents. Documents can be private, shared with specific users, or visible to all signed-in users.

PostgreSQL stores users, sessions, document metadata, and JSON content. MinIO stores files. Kafka delivers cache invalidation events between service instances.

Every five minutes, each replica tries to acquire a PostgreSQL session advisory lock before recovering stalled uploads and deletions. If another replica holds the lock, the replica skips that run. Cleanup requires a direct PostgreSQL connection or session pooling.

## Run locally

Run Docker Compose from the repository root.

```sh
docker compose up --build -d
```

The API runs at `http://localhost:8080/api`. Database migrations run automatically on startup.

Open `http://localhost:8080/api/swagger` to browse the API.

Docker generates the Swagger specification during the build. After changing the API, run `docker compose up --build -d app` to rebuild the app. `docker compose start` reuses the existing container.

For Go builds and tests outside Docker, generate the ignored Swagger package first. With Go's bin directory on your PATH, run

```sh
go install github.com/swaggo/swag/cmd/swag@v1.16.6
go generate ./internal/http/handlers
```

Docker copies [config.yaml](internal/config/config.yaml) into the image. Rebuild after changing it. The included credentials are for local development only.

Stop with `docker compose stop`. The stack has no named data volumes, so treat local data as disposable.
