# Multi-instance review of docs-service

Reviewed commit `8255b9b` on 2026-12-29.

**Recommendation — hold production rollout.** Three replicas shared sessions, permissions and stored data successfully under normal conditions. The main blocker is deletion consistency. A replica can keep returning a deleted file after both PostgreSQL and MinIO have removed it. Concurrent initialization also caused failures in PostgreSQL and MinIO.

## Findings in priority order

### 1. High — a missed invalidation can leave deleted content readable

Two experiments distinguish a delay from a lost event.

* **Delayed event.** I read a JSON document and its owner list on all replicas, paused Kafka and deleted the document over HTTP on A. DELETE returned 200. Immediately and two seconds later, A returned 404 while B and C returned 200 and still listed it. All three returned 404 and omitted it from the list after Kafka resumed.
* **Missing event.** I warmed the caches for a JSON document and a 1 MiB file, then set their database rows to `DELETING` with old timestamps directly in the test database. This simulates a process stopping after the status change and before publication. After the real cleanup job removed the rows and the MinIO object, all three replicas returned 200 by ID, including the complete file bytes. The lists omitted both documents. Restarting C changed its response to 404 while A and B continued to return 200.

The [delete path](internal/domains/documents/documents.go#L138) commits the status before publishing. The [producer](internal/integrations/kafka/producer.go#L33) accepts messages into memory and logs delivery errors. The [cleanup job](internal/domains/scheduler/scheduler.go#L82) invalidates lists for recovered uploads but sends no invalidations for recovered deletions. A [cache hit](internal/domains/documents/documents.go#L103) skips the database status check, and the [LRU](pkg/lrucache/cache.go#L48) has no expiry. Eviction or a consumer reset can clear stale data, but there is no time bound.

**Fix first.** If reads starting after a successful DELETE must return 404, check current visibility in PostgreSQL before serving cached bytes, or bypass the document cache. Persist invalidations in the same transaction as the status change using an outbox with retries. Invalidate both the document and owner list on recovery. Expiry can bound staleness if delayed visibility is acceptable. An outbox alone still permits a delay.

### 2. High — simultaneous first uploads can fail

Three replicas each uploaded a distinct 1 MiB file to a fresh MinIO instance at the same time. One returned 200 and two returned 500. Both failures logged that the bucket already belonged to this account. Two rows remained `UPLOADING` with no object. Repeating the three uploads with the bucket present gave three 200s and byte-for-byte correct reads through other replicas.

[Bucket creation](pkg/minio/client.go#L37) checks existence and then creates the bucket. Several processes can observe it missing. Provision the bucket once before serving traffic, or handle the already-owned result by verifying access and continuing the existing rewind and retry. Keep other bucket errors visible. Add a concurrent first-upload test against an empty MinIO instance.

### 3. High — concurrent migrations can abort startup

The initial three-container launch succeeded. In a separate test, three independent processes called the repository's [migrator](pkg/goosemigrate/goosemigrate.go#L24) at the same scheduled instant against another empty database. One succeeded and two exited with SQLSTATE `23505` on `pg_class_relname_nsp_index` during migration table creation. [Application startup](internal/app/app.go#L64) treats this error as fatal.

Run migrations as a deployment step before replicas start, or hold a dedicated PostgreSQL advisory lock across the entire migration sequence, including version table initialization. Test with synchronized starts and automatic restarts disabled so retries cannot hide failures.

### 4. Medium — the API, Swagger and HTTP tests disagree

* [Swagger routing](internal/http/server.go#L34) redirects the README URL `/api/swagger` to `/swagger/index.html`, which returned 404. The direct paths `/api/swagger/index.html` and `/api/swagger/doc.json` returned 200. The generated document-by-ID spec listed GET and HEAD only. Fix the redirect, add DELETE documentation and test the complete redirect chain.
* [The HTTP tests](internal/http/server_test.go#L103) use bearer authentication and query parameters for bodyless requests. The [middleware](internal/http/middlewares/auth.go#L37) and [list handler](internal/http/handlers/documents_list.go#L29) expect JSON fields. Live bearer-only HEAD and bearer-plus-query list calls returned 401. JSON bodies worked. Support bearer authentication and query filters for ordinary GET and HEAD clients, then align the tests and specification. Keep existing callers in mind when changing the contract.

### 5. Medium — memory and cleanup costs grow with replica count

* [Uploads](internal/http/handlers/document.go#L101) and [downloads](internal/repositories/s3/files.go#L39) read whole files into memory. With [the supplied limits](internal/config/config.yaml), 20 cached files of 60 MiB each represent 1,200 MiB of payload per replica, before concurrent requests and allocation overhead. This is a sizing estimate. Stream large files, cache metadata separately and limit cached bytes.
* The [session advisory lock](internal/repositories/postgres/cleanup.go#L21) protects overlapping runs. PostgreSQL logs showed three sequential scans within about two seconds, each with its own lock and unlock. Only the first had work. For larger deployments, record the last successful run under the lock or schedule one worker. [The scan](internal/repositories/postgres/documents.go#L249) also loads every eligible row including JSON bodies. Select only required fields and process bounded batches.

## What worked

| Three-replica check | Observed result |
| --- | --- |
| Register, log in and use the same session across replicas | Successful. Logout on C caused 401 on all three. |
| Private, explicitly shared and public JSON documents | The grantee could read shared and public content. Another user saw only public content. A grantee's DELETE and a non-owner's cached private file GET returned 403. |
| 30 concurrent JSON creates distributed across A, B and C | 30 returned 200. All three lists showed all 30 names at the 500 ms check. |
| Three concurrent DELETE requests for one document | One 200 and two 404s. The document and a separately deleted file were absent from all lists and returned 404 at the 500 ms check. |
| File HEAD and GET | HEAD returned the correct size, an ETag and no body. All three replicas served identical bytes. |
| Scheduled recovery | The five-minute job restored an upload with an existing object to `OK`, cleared two missing-object uploads and completed the two pending deletions. The stale cache issue above remained. |

## Automated checks

| Command | Result |
| --- | --- |
| `go vet ./...` | Passed. |
| `go test -count=1 ./...` | Failed in `internal/http`. `TestSwagger` expected a redirect at `/swagger` and got 404. `TestFileHeadAndGet` and `TestListCacheAndDelete` got 401. |
| `go test -v -count=1 ./internal/repositories/postgres` | `TestDocumentLifecycle` passed with `DOCS_TEST_DATABASE_URL` set to the isolated database. It skips without that variable. |
| `go test -race -count=1 ./pkg/lrucache ./internal/repositories/postgres ./internal/http` | Cache and database tests passed. HTTP had the same three failures. No data race was reported in the executed tests. |

## Scope and reproduction notes

The test used the repository Docker build, three independently addressed app containers and one shared instance each of PostgreSQL 16, MinIO and Kafka with ZooKeeper. No existing service data was used. The checked-in [Compose file](docker-compose.yml#L15) publishes a fixed host port, so scaling it directly would cause a port conflict. A temporary override used dynamic loopback ports for the apps and PostgreSQL, removed broker and MinIO host bindings and disabled app restarts. In a deployment, route traffic through a single frontend to the internal replica ports.

For repeat runs, save this temporary override as `review.yaml` alongside the Compose file and use a fresh project name.

```yaml
services:
  app:
    ports: !override ["127.0.0.1::8080"]
    restart: "no"
  postgres:
    ports: !override ["127.0.0.1::5432"]
  broker:
    ports: !reset []
  minio:
    ports: !reset []
```

```sh
docker compose -p docs-review -f docker-compose.yml -f review.yaml up -d --build --scale app=3 app
docker compose -p docs-review -f docker-compose.yml -f review.yaml ps -a
```

Target the three published ports directly. Use JSON request bodies for authenticated reads and deletes. Perform the simultaneous file uploads before any other file write. To exercise the real scheduler without waiting an hour, backdate only the test rows by two hours and wait for the next five-minute tick. Check database rows, object storage, owner lists and direct GETs independently.

This was a functional review on one Docker host. It did not measure sustained throughput, memory usage, load balancer behavior or backend failover. The lost-event test injected database state deliberately. The broker pause tested a real HTTP delete with delayed delivery.
