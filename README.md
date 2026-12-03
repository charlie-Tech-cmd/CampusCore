# CampusCore

CampusCore is a modular School Management System (SMS) backend built with Go for higher education institutions. It follows a layered architecture with clear separation of concerns, making the codebase scalable, maintainable, and easy to extend.

**Status:** Under active development. Core identity, academic, payment,
notification, and portal foundations exist, but several institutional
workflows still require implementation and end-to-end verification.

---

## Features

### Authentication & Authorization

- JWT authentication
- Refresh token support
- Role-Based Access Control (RBAC)
- Profile management; student provisioning through admissions

### Academic Management

- Faculty management
- Department management
- Course management
- Course registration
- Enrollment management
- Academic result processing
- Transcript generation
- Timetable management
- Attendance management

### Infrastructure

- PostgreSQL integration
- Database migrations with `golang-migrate`
- Docker & Docker Compose support
- Environment-based configuration
- GitHub Actions continuous integration

### Partially implemented or planned

- Fee schedules, invoices/ledgers, reconciliation, and complete financial reporting
- Graduation and degree-audit workflows
- Clearance and hostel workflows
- Library management
- Public document verification
- Librarian and additional lecturer/finance portal workflows
- Advanced analytics and optional AI-assisted capabilities

---

## Technology Stack

| Category | Technology |
|----------|------------|
| Language | Go 1.24+ |
| Database | PostgreSQL |
| API | REST |
| Authentication | JWT |
| Database Migration | golang-migrate |
| Containerization | Docker & Docker Compose |
| CI | GitHub Actions |

---

## Architecture

CampusCore follows a layered architecture where each layer has a single responsibility.

```text
                Client
                   │
                   ▼
              REST API
                   │
                   ▼
            HTTP Handlers
                   │
                   ▼
         Business Services
                   │
                   ▼
      Repository Interfaces
                   │
                   ▼
             PostgreSQL
```

This structure keeps business logic independent from data access and delivery, making the application easier to test, maintain, and extend.

### Institution isolation

CampusCore uses a shared PostgreSQL schema with an `institution_id` on tenant-owned records. The request tenant is resolved from `<institution-slug>.<TENANT_BASE_DOMAIN>`; login, sessions, and access tokens are bound to that institution. Repositories scope reads and writes by institution, and composite foreign keys prevent records from referencing another institution's academic or financial data.

Set `TENANT_BASE_DOMAIN` to the production base domain and `DEFAULT_INSTITUTION_SLUG` to the seeded institution slug (`campuscore-demo-university` by default). In non-production environments, the bare base domain maps to the configured default institution; production requires a tenant subdomain. For local development, the default base domain is `localhost`.

Migration `000012_add_institution_tenancy` creates the institution table and backfills existing data into the default institution. Apply migrations before starting the updated server. The migration is the source of truth for database changes.

### Admissions intake

Admission applications, review history, document records, and workflow tokens are institution-scoped. Apply migrations through `000014_admission_documents_offers` before enabling this workflow.

Public `POST /api/v1/auth/register` is disabled and returns HTTP 410. Student accounts are provisioned only when an applicant accepts an offer, preventing self-registration from bypassing admission and account activation.

`POST /admission/apply` accepts public applications and returns a one-time `applicant_access_token`. Applicants upload documents to `POST /admission/documents` as multipart form data (`application_no`, `document_type`, and `file`) with that token as a bearer token. Uploads are stored in PostgreSQL, limited to 5 MB, and accept PDF, JPEG, or PNG content. Administrators can list and download documents and record verification decisions. An offer cannot be issued while a document type's latest upload is pending or rejected.

Application listing, review, document decisions, offer issuance, and activation resends require an authenticated administrator. Offer issuance and activation email require SMTP and `PUBLIC_BASE_URL`. Set `SMTP_HOST`, `SMTP_PORT` (587 by default), `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`, and `PUBLIC_BASE_URL`; production requires these settings and an HTTPS public base URL. SMTP delivery uses STARTTLS. Applicant, offer, and activation tokens are stored as hashes and expire after 30 days, 14 days, and 24 hours respectively.

Applicants can use the emailed offer and activation links in a browser; each opens a minimal confirmation form. API clients can instead call `POST /admission/offer/accept` with `{"token":"..."}` and `POST /admission/account/activate` with the token and a new password. If there is no existing same-institution student account for the applicant's email, acceptance creates an inactive student account and sends a one-time activation link. An existing active student account is linked rather than duplicated. The earlier administrator enrollment endpoint also remains available for linking an approved application to an existing same-institution student.

### Student course management

Authenticated students can use `POST /api/v1/student/courses/register` with
`{"course_code":"CSC401","session":"2025/2026","semester":"First"}` to register,
`GET /api/v1/student/courses` to list their enrollments, and
`DELETE /api/v1/student/courses?course=CSC401&session=2025%2F2026&semester=First`
to drop a course. Registration and course drops share the transactional
academic service so enrollment records and course capacity remain consistent.

### Performance and scalability status

Transcript generation loads metadata for the distinct course codes in one
tenant-scoped repository query, then groups and sorts results in
`O(R + C + S log S)` time, where `R` is the number of results, `C` is the
number of distinct courses, and `S` is the number of semesters. The dashboard
summary also retrieves its five aggregate values in one database statement;
this reduces request round-trips but is not a measured database-latency result.

Attendance, results, and notification list APIs accept `limit` and `offset`
(default 50, maximum 100). Responses remain JSON arrays for compatibility and
include `X-Page-Limit`, `X-Page-Offset`, `X-Page-Has-More`, and RFC 8288 `Link`
navigation metadata. Database queries fetch at most one extra row to determine
whether another page exists. Database startup validation uses
`DB_CONNECT_TIMEOUT` (10 seconds by default).

The student dashboard returns only five recent results and notifications while
calculating CGPA and unread counts over the complete histories in PostgreSQL.
Transcript generation still reads the complete result history because the
transcript includes all terms. No production-equivalent database or
representative workload was available to establish latency percentiles,
throughput, query plans, or index benefit. Do not treat source-level query-count
reductions as measured response-time improvements.

---

## Project Structure

```text
CampusCore/
├── cmd/
│   └── server/
├── database/
├── docker/
├── internal/
│   ├── academic/
│   ├── api/
│   ├── auth/
│   ├── config/
│   ├── governance/
│   ├── middleware/
│   ├── models/
│   ├── notification/
│   ├── repository/
│   ├── services/
│   └── websocket/
├── .github/
├── go.mod
└── README.md
```

---

## Getting Started

### Prerequisites

- Go 1.24 or later
- PostgreSQL
- Docker (optional)

### Clone the Repository

```bash
git clone https://github.com/charlie-Tech-cmd/CampusCore.git
cd CampusCore
go mod download
```

### Configure and run locally

Copy the development environment template. It contains local-only credentials;
replace them before using any shared or deployed environment.

```powershell
Copy-Item .env.example .env
# Optional: start a local PostgreSQL instance with Docker Compose.
docker compose up -d postgres
# Start the API after PostgreSQL is available.
go run ./cmd/server
```

On macOS/Linux, use `cp .env.example .env` for the first command. Docker is
optional; the application can use any PostgreSQL instance configured through
the `DB_*` environment variables. The server applies pending migrations at
startup.

Operational endpoints are `GET /health` (process liveness), `GET /readyz`
(database readiness), and `GET /metrics` (Prometheus format). See
[docs/operations.md](./docs/operations.md) for staging/production configuration,
monitoring, backups, restoration, and rollback guidance.

`PAYMENT_CREDENTIAL_ENCRYPTION_KEY` and
`NOTIFICATION_PAYLOAD_ENCRYPTION_KEY` must each be exactly 32 bytes when their
respective production integrations are configured. Keep them in the deployment
platform's secret manager, not in source control.

### Provider-agnostic payments

Payment gateways are selected per institution. The backend exposes the provider
registry behind `internal/payments.Provider`; Paystack is currently the
initial adapter. Finance workflows depend on the normalized provider contract,
not on Paystack response fields.

Institution administrators with `admin` or `bursar` access can manage payment
configuration through:

- `GET /api/v1/payments/config`
- `PUT /api/v1/payments/config/update`
- `POST /api/v1/payments/config/test`
- `POST /api/v1/payments/initialize`
- `POST /api/v1/payments/webhook`

Configuration responses never include credential values. Provider credentials
are AES-GCM encrypted and payment webhooks are accepted only after provider
signature verification and institution-scoped duplicate-event protection.

To add a gateway, implement `payments.Provider` and register the adapter in
`cmd/server/server.go`. The adapter should normalize amounts in the provider's
minor-unit convention, validate supported currencies, verify signatures, and
map provider statuses to the common payment status values.

### Notifications

In-app notifications are available at `GET /api/v1/notifications`, with
per-user read endpoints at `/api/v1/notifications/read` and
`/api/v1/notifications/read-all`. Email/SMS delivery is stored in a PostgreSQL
outbox and processed by background workers; transient failures use exponential
backoff and eventually move to a dead-letter state. Notification contents are
AES-GCM encrypted in the outbox using `NOTIFICATION_PAYLOAD_ENCRYPTION_KEY`
(32 bytes). Keep this key in deployment secrets and back it up securely.

Institution administrators can configure available channels and templates:

- `GET|PUT /api/v1/notifications/settings/channels`
- `GET|PUT /api/v1/notifications/settings/templates`
- `GET|POST /api/v1/notifications/settings/dead-letter`

Templates support `{{.Title}}`, `{{.Message}}`, and `{{.UserID}}`. SMTP uses
deployment-managed credentials. SMS uses an HTTPS JSON gateway adapter
configured through `SMS_API_URL`, `SMS_API_TOKEN`, and `SMS_SENDER_ID`. An
institution cannot enable a channel unless a sender is configured. To integrate
a vendor with a different SMS API, implement `notification.Sender` and register
it in `cmd/server/server.go`.

### Run the Application

```bash
go run ./cmd/server
```

### Run Tests

```bash
go test ./...
go vet ./...
go build ./...
go test -race ./...
```

The race detector requires a CGO-enabled toolchain and a supported C compiler.
The migration integration test runs when
`CAMPUSCORE_MIGRATION_TEST_DATABASE_URL` is set. Use only a disposable,
empty PostgreSQL database whose name ends in `_migration_test`; CI provisions
an isolated PostgreSQL service for this check.

Frontend checks (run from `frontend/`):

```bash
npm ci
npm test
npm run lint
npm run build
```

### Format Code

```bash
go fmt ./...
```

---

## Implemented Modules

- ✅ Authentication
- ✅ Authorization (RBAC)
- ✅ Student Profile Management
- ✅ Faculty Management
- ✅ Department Management
- ✅ Course Management
- ✅ Enrollment
- ✅ Course Registration
- ✅ Academic Results
- ✅ Transcript Generation
- ✅ Timetable Management
- ✅ Attendance Management
- ✅ Database Migrations
- ✅ Docker Support
- ✅ GitHub Actions CI

---

## Roadmap

See the [prioritized development roadmap](./docs/development-roadmap.md) for
phase status, dependencies, milestone priorities, and verification gates.

---

## Development Status

CampusCore is actively evolving into a comprehensive academic management platform.

Recent milestones include:

- Session-bound JWT access and refresh tokens with PostgreSQL-backed logout revocation
- Attendance writes are admin-only until lecturer-course assignments can be verified
- Complete academic management foundation
- Transcript generation engine
- PostgreSQL repository layer
- Dockerized development environment
- Automated GitHub Actions CI pipeline

Future development will focus on administrative modules, frontend applications, and deployment.

---

## Contributing

Contributions, suggestions, and feedback are welcome. Feel free to fork the repository, open an issue, or submit a pull request.

---

## License

This project is currently developed for learning, portfolio, and educational purposes. A project license will be added before the first stable release.