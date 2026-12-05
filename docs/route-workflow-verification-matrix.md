# Route and Workflow Verification Matrix

This is a route-registration and existing-test inventory for the API. It
records declared route gates, not a guarantee that every handler enforces
object-level permissions or tenant isolation. Verify those in the handler,
service, repository, and integration tests before treating a workflow as
complete.

## Route declarations

Unless a method appears in the route pattern, the method is not constrained by
the router pattern and must be checked in the handler. `/api/v1` routes are
registered in [`router.go`](../cmd/server/router.go); additional legacy
student routes and operational routes are registered in
[`server.go`](../cmd/server/server.go).

| Domain | Route pattern(s) | Authentication and declared role gate |
|---|---|---|
| Operational | `/`, `/health`, `GET /readyz`, `GET /metrics` | No user authentication. Tenant resolution bypasses these paths. Readiness checks PostgreSQL; metrics access must be restricted at the network boundary. |
| Authentication | `/api/v1/auth/register`, `/login`, `/refresh` | Public handler routes. Registration is disabled by the current application contract; verify its response when changing account onboarding. |
| Authentication | `/api/v1/auth/logout`, `/api/v1/auth/me` | `Authenticate`; any authenticated role. |
| Admissions | `POST /admission/apply`, `POST /admission/documents`, `/admission/offer/accept`, `/admission/account/activate` | No route-level session gate. Handlers use applicant or one-time tokens where required; verify token scope, expiry, and institution binding. |
| Admissions | `GET /admission`, `GET /admission/application`, `POST /admission/approve`, `/reject`, `/enroll`, `GET /admission/documents`, `GET /admission/documents/file`, `POST /admission/documents/verify`, `POST /admission/offer`, `POST /admission/account/resend-activation` | `Authenticate` plus `admin`. |
| Reports | `POST /api/v1/reports/dashboard`, `GET /api/v1/reports/admissions` | `Authenticate` plus `admin`. |
| Faculty and department reads | `/api/v1/faculties`, `/api/v1/departments`, `/api/v1/departments/get` | `Authenticate`; no route-level role restriction. |
| Department writes | `/api/v1/departments/create`, `/update`, `/delete` | `Authenticate` plus `admin`. |
| Student workspace | `/api/v1/student/dashboard`, `/api/v1/student/profile`, `/api/v1/student/profile/update`, `/api/v1/student/support/tickets`, `/api/v1/student/transcript` | `Authenticate` plus `student`. |
| Student course registration | `POST /api/v1/student/courses/register`, `GET` and `DELETE /api/v1/student/courses` | `Authenticate` plus `student`. |
| Student results | `/api/v1/results/student` | `Authenticate` plus `student`. |
| Attendance writes and administration | `/api/v1/attendance/mark`, `/update`, `/delete`, `/list`, `/course` | `Authenticate` plus `admin`. Lecturer writes remain intentionally unavailable until authoritative course assignments can be checked. |
| Attendance reads | `/api/v1/attendance/get` | `Authenticate` plus `student`, `lecturer`, or `admin`; resource ownership must still be enforced by the handler/service. |
| Attendance reads | `/api/v1/attendance/student` | `Authenticate` plus `student` or `admin`. |
| Attendance reads | `/api/v1/attendance/lecturer` | `Authenticate` plus `lecturer` or `admin`. |
| Course reads | `/api/v1/courses`, `/get`, `/department` | `Authenticate`; no route-level role restriction. |
| Course writes | `/api/v1/courses/create`, `/update`, `/delete` | `Authenticate` plus `admin`. |
| Results administration | `/api/v1/results/submit`, `/course`, `/update`, `/delete` | `Authenticate` plus `admin`. |
| Result approval | `/api/v1/faculty/results/advance`, `/api/v1/faculty/results/reject` | `Authenticate` plus `lecturer` or `admin`. The governance model has no separate `HOD` or `dean` role; approval tiers are represented by result state. Confirm the actor is authorized for the specific result/course. |
| Payments | `/api/v1/payments/config`, `/config/update`, `/config/test`, `/refund`, `/api/v1/payments` | `Authenticate` plus `admin` or `bursar`. |
| Payments | `/api/v1/payments/initialize` | `Authenticate`; no route-level role restriction. Verify the handler binds the transaction to the authenticated user and institution. |
| Payments | `/api/v1/payments/webhook` | No user authentication wrapper; provider signature and replay/idempotency checks are the security boundary. |
| Notifications | `GET /api/v1/notifications`, `POST /api/v1/notifications/read`, `/read-all` | `Authenticate`; no route-level role restriction. Confirm every operation is scoped to the current user and institution. |
| Notification administration | `/api/v1/notifications/settings/channels`, `/settings/templates`, `/settings/dead-letter` | `Authenticate` plus `admin`. |
| Legacy profiles | `GET` and `PUT /students/profile` | `Authenticate`; no route-level role restriction. Confirm the handler derives the profile subject from the authenticated identity rather than trusting a supplied identifier. |
| Legacy student APIs | `/api/student/dashboard`, `/register-course`, `/courses`, `/drop-course`, `/results`, `/transcript` | Bearer access token through `JWTAuth`; no `RequireRole` wrapper in the route registration. Verify role and self-access in each handler/service. These overlap conceptually with versioned student routes. |

`Authenticate` accepts the session cookie or a bearer access token and checks
the tenant context. The separate `JWTAuth` middleware used by legacy routes
accepts bearer tokens. Tenant resolution is applied around the router in
[`newServer`](../cmd/server/server.go); most paths require a tenant host, while the operational paths
listed above bypass tenant resolution. See
[`internal/middleware/auth.go`](../internal/middleware/auth.go),
[`internal/middleware/jwt.go`](../internal/middleware/jwt.go), and
[`internal/middleware/tenant.go`](../internal/middleware/tenant.go).

## Existing test evidence

| Evidence | What it exercises | What it does not establish |
|---|---|---|
| [`cmd/server/router_security_test.go`](../cmd/server/router_security_test.go) | Selected role denials, authentication-required cases, student course routes, and selected admin-only admission routes. | Every registered route; production PostgreSQL/repository wiring; or object ownership across every route. |
| Full-router payment/profile tests | Actual `registerRoutes` with the same `Logger -> metrics -> Recovery -> TenantMiddleware.Resolve -> router` wrapper used by `newServer`; exercises signed cookie/JWT authentication, tenant host resolution, cross-institution rejection, payment ownership, and profile identity tampering. | Institution, user, invoice, provider, and revocation repositories are test doubles; this is not a PostgreSQL end-to-end workflow or coverage for every route. |
| [`internal/middleware/tenant_test.go`](../internal/middleware/tenant_test.go) | Tenant selection from host, unknown-host rejection, and operational-path bypass. | End-to-end tenant isolation for every API route and repository operation. |
| [`internal/api/attendance_handler_test.go`](../internal/api/attendance_handler_test.go) | Selected attendance ownership cases, including own-record access and a lecturer outside their own records. | All attendance filters, write paths, and institution-tampering cases. |
| Handler, service, and repository tests across [`internal/api/`](../internal/api/), [`internal/services/`](../internal/services/), and [`internal/repository/`](../internal/repository/) | Domain-specific behavior for the tested cases. | Full production workflows merely because a unit or SQL-mock test exists. Record each test against the workflow it proves. |

### Focused payment and profile matrix

| Endpoint | Verified cases | Policy or remaining limitation |
|---|---|---|
| `POST /api/v1/payments/initialize` | Missing authentication, expired/revoked access, cross-tenant session, client-supplied institution ID, student identity binding, tenant-scoped student lookup, cross-tenant invoice rejection, missing/invalid data, provider failure, and unsupported method. | Route policy remains authenticated-only. Non-student authenticated roles can initialize for a student in the resolved institution; the endpoint does not authorize cross-institution records. Idempotency replay and cross-student key reuse are additionally covered at the payment service/repository boundary. |
| `POST /api/v1/payments` verification | Invalid reference and a reference used under another institution. | Tests compose route/middleware context with a verifier stub; provider/database verification remains covered separately by service/repository tests. |
| `GET/PUT /students/profile` | Authentication, expired/revoked access, tenant mismatch, authenticated own-ID lookup/update, identifier and role-field tampering, malformed update data, and unsupported method. | This compatibility route allows any authenticated role but always binds the operation to the authenticated user. |
| `GET /api/v1/student/profile` | Wrong role and unsupported role rejected. | Full valid-response test for this separate student handler remains outside this focused matrix. |

## Gaps to close

1. Add a machine-reviewable test mapping for each sensitive route, including
   unauthenticated access, wrong-role access, another user's identifier, and
   another institution's identifier.
2. Exercise tenant resolution and authorization together through the
   production server middleware, not only through `registerRoutes` or
   middleware tests in isolation.
3. Audit every route with authentication but no explicit role gate, including
   payment initialization, course/faculty/department reads, legacy profiles,
   notifications, and legacy student APIs.
4. Verify webhook signature failures, replay protection, idempotency, and
   tenant binding; verify applicant one-time tokens cannot cross institutions
   or be reused after expiry/consumption.
5. Reconcile the legacy `/api/student/...` routes with versioned
   `/api/v1/student/...` routes. Keep one authoritative workflow per operation
   or document a compatibility plan and test both contracts.
6. Link each row to integration tests once available and update this matrix
   when routes or authorization policies change.

Until these gaps are closed, route-gate declarations should not be described
as complete object-level authorization or cross-tenant verification.
