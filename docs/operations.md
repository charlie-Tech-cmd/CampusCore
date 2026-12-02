# Deployment and Operations

CampusCore can run as a Go process or as a container and uses PostgreSQL as its
database. Docker Compose is optional and is currently provided for local
PostgreSQL only; Kubernetes, Redis, and a particular cloud provider are not
required.

## Local development and tests

1. Copy `.env.example` to `.env`. Its credentials are for local development
   only.
2. Start PostgreSQL with `docker compose up -d postgres`, or configure an
   existing database through the `DB_*` variables.
3. Run `go run ./cmd/server`. The server validates configuration, applies
   pending migrations, and then starts the HTTP listener.
4. Run `go test ./...`, `go vet ./...`, and `go build ./...`. The optional
   migration integration test requires
   `CAMPUSCORE_MIGRATION_TEST_DATABASE_URL` to point to a disposable empty
   database whose name ends with `_migration_test`.

The local template uses a development JWT secret, a local-only database
password, and `DB_SSLMODE=disable`. Never reuse those values in staging or
production. Do not run `docker compose down -v` unless you intend to delete the
local PostgreSQL volume and its data.

## Staging

- Use an isolated PostgreSQL database and staging-only credentials, JWT
  signing key, encryption keys, mail credentials, and tenant domain.
- Build and deploy an immutable image tagged with the source revision. Verify
  startup logs and `GET /readyz` before directing test traffic to the service.
- The application currently runs migrations during startup. Start one
  application instance first, allow it to finish migration and become ready,
  then scale out. Check logs and database migration state if startup fails.
- Exercise the critical login, admission, registration, result, payment, and
  notification workflows before promoting the image.
- Keep staging data synthetic or appropriately de-identified.

## Production configuration and deployment

Supply configuration through the runtime environment or a secrets manager;
do not bake `.env` files or secrets into the image. Production configuration
is validated at startup and requires:

- `APP_ENV=production`, a unique `JWT_SECRET` of at least 32 bytes, secure
  cookies, and a non-local tenant base domain.
- `TLS_CERT_FILE` and `TLS_KEY_FILE` for the HTTP server, mounted read-only
  from the platform's secret store. The service itself serves HTTPS in
  production; configure any external load balancer to preserve TLS to the
  application.
- A non-default `DB_PASSWORD` and `DB_SSLMODE` set to `require`, `verify-ca`,
  or preferably `verify-full`. Prefer `verify-full` when the database
  provider's certificate chain is available to the runtime.
- A 32-byte `PAYMENT_CREDENTIAL_ENCRYPTION_KEY` and configured production
  SMTP settings. Configure a separate 32-byte
  `NOTIFICATION_PAYLOAD_ENCRYPTION_KEY` when email or SMS senders are enabled.
  Back up encryption keys independently and securely; database backups alone
  cannot recover encrypted values.

Build the container from the repository root with `docker build -t
campuscore:<revision> .`. The image runs as a non-root user, includes the
migration files, and checks `/readyz`. Run one instance first so startup
migrations complete; only then scale to the required number of application
instances. Size `DB_MAX_OPEN_CONNS` against the database's connection limit and
the total number of application instances.

The process handles termination signals and uses `SERVER_SHUTDOWN_TIMEOUT`
for HTTP draining and `NOTIFICATION_SHUTDOWN_TIMEOUT` for the worker. Set the
platform's termination grace period longer than the sum of both values because
HTTP draining and worker shutdown happen sequentially. Liveness is
`GET /health`; readiness is `GET /readyz` and returns 503 when PostgreSQL
cannot be reached.

## Logging and metrics

Production logs are structured JSON; non-production logs are structured text.
HTTP request logs include method, path, status, duration, and remote address.
Restrict log access and retention in line with institutional privacy
requirements.

`GET /metrics` exposes Prometheus-format Go runtime, process, request-count,
and request-duration metrics. It does not label requests by path or student
identifier. This endpoint is unauthenticated: allow access only from trusted
monitoring networks at the load balancer or service network boundary. Useful
Prometheus queries include:

```promql
sum(rate(campuscore_http_requests_total[5m]))
sum(rate(campuscore_http_requests_total{code=~"5.."}[5m]))
histogram_quantile(0.95, sum by (le) (rate(campuscore_http_request_duration_seconds_bucket[5m])))
```

Define alert thresholds from a representative staging/production baseline;
the repository does not claim measured production latency or availability
targets. Forward structured error logs to the deployment platform's monitoring
or error-reporting service. No external monitoring provider is required by the
application.

## Backups and restoration

The application does not create database backups. Configure PostgreSQL
provider-managed automated backups or a scheduled, encrypted `pg_dump` process.
Choose retention, recovery-point objective (RPO), and recovery-time objective
(RTO) with the institution's data-retention and continuity requirements. Test
restores regularly; a successful backup job alone does not verify recovery.

Example custom-format backup using PostgreSQL client environment variables
(provide credentials through a secure `.pgpass`/`PGPASSFILE` or provider
identity mechanism):

```sh
export PGHOST=database.example.edu
export PGPORT=5432
export PGUSER=campuscore_backup
export PGDATABASE=campuscore
export PGSSLMODE=verify-full
pg_dump --format=custom --no-owner --no-acl --file=campuscore.dump
```

Inspect the archive with `pg_restore --list campuscore.dump`, then restore to a
new, isolated database and validate the application before any cutover:

```sh
createdb campuscore_restore
pg_restore --no-owner --no-acl --dbname=campuscore_restore campuscore.dump
```

Do not restore over the live database as the first recovery step. Preserve the
original database until the restored copy has been checked and the cutover has
been approved. Restore the matching encryption keys from their separate
protected backup as well.

## Release rollback

Keep the previous immutable image available. On a failed release, stop
promotion and redeploy the previous image only if its code is compatible with
the current database schema. Use backward-compatible, expand/contract schema
changes for rolling deployments. Do not automatically run down migrations as
an application rollback; they can delete data or make the previous version
incompatible. If a migration is not safely reversible, follow the institution's
approved database restore and cutover procedure instead.
