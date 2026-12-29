# docs-service

A Go stateless service for storing files and JSON documents. Documents can be private, shared with specific users, or visible to all signed-in users.

PostgreSQL stores users, sessions, document metadata, and JSON content. MinIO stores files. Kafka delivers cache invalidation events between service instances.

## Run locally

Run Docker Compose from the repository root.

```sh
docker compose up --build -d
```

The API runs at `http://localhost:8080/api`. Database migrations run automatically on startup.

Docker copies [config.yaml](internal/config/config.yaml) into the image. Rebuild after changing it. The included credentials are for local development only.

Stop with `docker compose stop`. The stack has no named data volumes, so treat local data as disposable.

## API basics

Register via `POST /api/register` with JSON fields `login`, `pswd`, and `token` (use `app.admin_token` from the config). Sign in via `POST /api/auth` with `login` and `pswd` to get `response.token`.

| Method | Path | Action |
| --- | --- | --- |
| POST | `/api/docs` | Submit form fields `meta` and either `json` or `file`. |
| GET | `/api/docs` | List documents. Include a positive `limit`. |
| GET / HEAD | `/api/docs/:id` | Retrieve content or check headers. |
| DELETE | `/api/docs/:id` | Delete a document. |

For creation, put the session `token` in the `meta` JSON alongside `name` and the boolean `file` flag. For file uploads, include `mime` and use multipart form data. For the other document operations, send `token` in the JSON body, including on GET requests.
