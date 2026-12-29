# docs-service

A Go stateless service for storing files and JSON documents. Documents can be private, shared with specific users, or visible to all signed-in users.

PostgreSQL stores users, sessions, document metadata, and JSON content. MinIO stores files. Kafka delivers cache invalidation events between service instances.

## Run locally

Run Docker Compose from the repository root.

```sh
docker compose up --build -d
```

The API runs at `http://localhost:8080/api`. Database migrations run automatically on startup.

Open `http://localhost:8080/swagger` to browse the API.

Docker copies [config.yaml](internal/config/config.yaml) into the image. Rebuild after changing it. The included credentials are for local development only.

Stop with `docker compose stop`. The stack has no named data volumes, so treat local data as disposable.