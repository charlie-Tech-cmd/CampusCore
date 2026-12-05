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

### Focused payment and profile route evidence

The rows below cover only routes exercised by the focused payment/profile
security tests; other route declarations and tests elsewhere in the suite are
not thereby verified. `PASS` refers to `go test -count=1 ./cmd/server` and does
not imply PostgreSQL-backed verification. The full-router cases use the
production router and composed middleware but substitute repositories and
provider behavior with test doubles.

| Route and method | Authentication and allowed roles | Institution-scoping requirement | Ownership requirement | Test cases and result | Remaining gaps |
|---|---|---|---|---|---|
| `POST /api/v1/payments/initialize` | `Authenticate` (session cookie or bearer access token); no route role gate, so any valid authenticated role is allowed. Student and bursar tested. | Resolve institution from request host; reject a session/token for a different institution. Ignore client-supplied `institution_id`. | A student is bound to their authenticated ID. Other authenticated roles may specify a student, but that student and any invoice must belong to the resolved institution; an invoice must belong to the specified student. | **PASS.** Missing auth; expired token; revoked session; tenant mismatch; missing/malformed/invalid data; student ID tampering; bursar-supplied student accepted; cross-institution student and cross-institution/other-student invoice rejected before provider call; valid invoice accepted; invoice ownership lookup failure fails closed; client institution ID ignored; provider failure; unsupported `GET`. Service tests separately cover matching idempotency replay and cross-student idempotency-key reuse. | No real PostgreSQL repositories or records exercised; provider is a test double. Other authenticated roles are not individually tested. Idempotency behavior is not verified through the composed router. |
| `POST /api/v1/payments` | `Authenticate`; `admin` or `bursar`. A student denial is covered by `TestSecuritySensitiveRoutesRejectUnauthorizedRoles` (that case uses the test’s default `GET` method); valid bursar requests reach verification tests. | The verification operation must use the resolved institution; cross-institution references must fail. | Payment reference must be valid for the institution. Student-level ownership and successful verification are not established by these route tests. | **PASS.** Student role rejected at the route gate; invalid reference rejected; reference belonging to another institution rejected. The composed-router reference cases use a verifier/service test double. | No successful verification case, POST-specific wrong-role case, unsupported-method case, or real PostgreSQL/provider verification. |
| `GET /students/profile` | `Authenticate`; no route role gate (any authenticated role). Student tested. | Host-resolved institution must match the authenticated session/token institution; profile lookup is institution-scoped. | Return only the authenticated user’s profile; ignore a different `id` query parameter. | **PASS.** Missing auth; expired token; revoked session; cookie/JWT tenant mismatch; matching-institution cookie/JWT accepted; request with another user’s query ID resolves only the authenticated user. | No real PostgreSQL profile lookup; non-student role behavior is not individually tested. |
| `PUT /students/profile` | `Authenticate`; no route role gate (any authenticated role). Student tested. | Update must use the authenticated institution, not request-supplied identifiers. | Update only the authenticated user’s editable profile fields; ignore caller-supplied ID, role, department, and level. | **PASS.** Malformed body rejected; tampered query/body identity and protected fields ignored; unsupported `POST` rejected. | No unauthenticated `PUT` case or real PostgreSQL update. |
| `GET /api/v1/student/profile` | `Authenticate` plus `student`; other roles are denied. | Tenant middleware resolves the institution and authentication compares it with the session/token. | Handler uses the authenticated session’s institution and user ID; positive self-profile ownership is not established by the route tests. | **PASS for negative cases only.** `lecturer` and unsupported `alumni` roles rejected; unsupported `POST` rejected. | No successful student response, unauthenticated case, tenant-mismatch case, or PostgreSQL ownership test for this versioned route. |
| `PUT /api/v1/student/profile/update` | `Authenticate` plus `student`; other roles are denied. | Tenant middleware resolves the institution; authentication rejects a session for a different resolved tenant. The service update is scoped by institution, user ID, and student role. | Handler takes the user ID and institution from the authenticated session and only accepts editable profile fields. | Route test covers unauthenticated, wrong-role, known cross-tenant host, identity/protected-field injection, and unsupported-method requests. PostgreSQL test compares persisted rows for a self-update and verifies cross-user and cross-institution rows remain unchanged; CI prepares a separate profile integration database. | PostgreSQL integration requires `CAMPUSCORE_PROFILE_TEST_DATABASE=campuscore_profile_migration_test` and `CAMPUSCORE_MIGRATION_TEST_DATABASE_URL`. It has not been run locally when that opt-in is absent. |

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
