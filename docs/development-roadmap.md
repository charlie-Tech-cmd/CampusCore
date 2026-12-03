# CampusCore Development Roadmap

Reviewed against repository revision `529bed5`. This is a prioritized
implementation plan, not a production-readiness declaration. A handler, table,
or UI screen is not considered verified until its complete workflow and
authorization boundaries are tested.

## Current assessment

| Phase | Status | Priority | Current evidence and remaining work |
|---|---|---:|---|
| 0. Repository audit | Planning baseline complete; workflow audit ongoing | P0 | The repository and recent milestones have been inventoried. A complete route/role/tenant-to-test matrix and end-to-end workflow verification remain. |
| 1. Backend foundation | In progress | P0 | Go service/repository/API layers, migrations, CI checks, tenant scoping, and transactional course registration exist. Continue closing route-contract, integrity, and coverage gaps before expanding workflows. |
| 2. Identity and administration | Partially implemented | P0 | JWT/RBAC, tenant resolution, session revocation, and institutional administration exist. Verify every sensitive operation against both role and resource; lecturer-course assignment and broader audit coverage remain gaps. |
| 3. Academic workflows | Partially implemented | P1 | Admissions, course registration, results, and transcripts have backend workflows. Verify lifecycle edge cases end to end; graduation and degree-audit workflows remain outstanding. |
| 4. Attendance and timetable | Partially implemented | P1 | Attendance and timetable APIs/services exist. Attendance writes remain restricted where lecturer assignment cannot be verified; scheduling conflict handling and reporting require verification. |
| 5. Finance and payments | Partially implemented | P1 | A provider abstraction and Paystack integration exist. Complete and verify institution fee schedules, invoices/ledgers, reconciliation, refunds, and financial reporting before treating finance as complete. |
| 6. Notifications and communication | Delivery infrastructure implemented; event coverage to verify | P2 | In-app notifications, PostgreSQL outbox delivery, SMTP/SMS adapters, retries, templates, and dead-letter handling exist. Verify every business-event trigger and provider failure path. |
| 7. Frontend completion | Partially implemented | P2 | A responsive role-based portal is present and integrates supported APIs. Complete workflows only as backend contracts become verified; librarian and some finance/lecturer capabilities remain unavailable. |
| 8. Distinctive capabilities | Mostly not started | P3 | Admission documents and reporting foundations exist. Public document verification, richer analytics, low-bandwidth/offline capabilities, and optional AI require separate evidence and scope decisions. |
| 9. Performance and security | Ongoing; measurements incomplete | P0 continuous gate | Tenant/JWT fixes, bounded pagination, dashboard query improvements, and CI checks exist. Production-like load, query-plan, latency-percentile, and failure measurements have not been established. |
| 10. Production release preparation | Partially implemented | P1 | Deployment guidance, readiness, metrics, structured logs, backup/restore and rollback procedures, and a container CI build are present. A real staging deployment, restore exercise, and operational handover remain. |

These statuses describe implementation evidence, not guaranteed availability.
In particular, no production-equivalent workload or database was used to
establish latency targets, and a Docker image has not been built in the local
development environment.

## Prioritized milestones

### P0 — Establish the correctness baseline (Phases 0–2)

1. Build a route/workflow matrix that records role, tenant/resource boundary,
   expected state transitions, repository operations, and focused tests.
2. Verify critical flows against a disposable PostgreSQL database, including
   clean migrations, admission activation, registration/drop, results,
   payment/webhook idempotency, notification delivery, and logout revocation.
3. Add negative authorization tests for cross-tenant identifiers and
   resource-level access. Keep lecturer attendance writes unavailable until
   course assignment can be proven from authoritative data.
4. Resolve remaining data-integrity and route-contract gaps discovered by the
   matrix before starting new feature work.

**Exit gate:** critical workflows have repeatable automated tests; migration
from an empty database passes; no known authorization bypass remains in the
tested surface; Go tests, vet, and build pass.

### P1 — Complete the institutional workflows (Phases 3–5)

1. Close academic lifecycle gaps, including the supported graduation/degree
   audit scope and transcript/result edge cases.
2. Define and implement the lecturer assignment and timetable conflict rules
   needed for safe attendance and schedule workflows.
3. Establish finance domain rules for fee schedules, invoices, ledgers,
   reconciliation, refunds, and reporting; preserve the payment provider
   abstraction and verify provider/webhook contracts.

**Exit gate:** each workflow has documented role/resource rules, transactional
state transitions, migration coverage where applicable, and positive and
negative integration tests.

### P2 — Verify communication and complete supported portal journeys (Phases 6–7)

1. Enumerate notification-producing events and verify channel selection,
   templates, retries, dead-letter recovery, and duplicate-delivery behavior.
2. Connect portal screens only to supported APIs; maintain explicit
   unavailable states where backend workflows do not exist.
3. Test keyboard operation, narrow-screen layouts, form errors, loading and
   empty states, and the critical journeys for each supported role.

**Exit gate:** supported role journeys pass API/component or end-to-end tests;
external provider outages do not block normal HTTP requests.

### P3 — Add differentiating capabilities selectively (Phase 8)

Prioritize third-party document verification and administrative reporting only
after privacy boundaries, authorized data sources, and operational ownership
are specified. Evaluate low-bandwidth/PWA work using bundle, payload, and
network-condition measurements. Treat AI as optional; keep outputs grounded,
reviewable, tenant-scoped, and unable to make consequential record changes.

**Exit gate:** each capability has a documented user problem, privacy/security
review, acceptance criteria, and a tested fallback when optional services are
unavailable.

### Continuous gate — Measure and harden (Phase 9)

Run security and performance checks throughout the phases, not only before
release. Establish a representative baseline before setting latency or
throughput targets. Measure p50/p95/p99, error rate, throughput, and database
query time under realistic data and concurrency. Use safe test data for
`EXPLAIN (ANALYZE, BUFFERS)`; add indexes only when a measured query plan
justifies them. Preserve tenant-boundary, authentication, payment-webhook,
concurrency, timeout, and recovery tests.

**Exit gate:** measured targets are agreed for a stated deployment profile;
critical tests pass under load and failure conditions; no improvement is
claimed without comparable before/after measurements.

### P1 release gate — Prepare and rehearse production (Phase 10)

1. Deploy an immutable build to staging using production-like configuration.
2. Exercise migrations, readiness/liveness, graceful shutdown, metrics/log
   collection, and rollback to the previous image.
3. Restore a database backup into an isolated environment and verify the
   application, encryption keys, and recovery procedure.
4. Record operational owners, alert response, secret rotation, retention, and
   recovery targets before production rollout.

**Exit gate:** staging and recovery drills pass, release/rollback steps are
reviewed, and the operational owner accepts the handover. Do not label the
system production-ready before these checks are complete.

## Working rules

- Keep milestones small enough to test and review independently.
- Prefer existing architecture and dependencies; document any justified
  deviation.
- Preserve working behavior and tenant isolation; never infer completion from
  the presence of a handler, model, migration, or screen.
- Run the smallest relevant tests after each change, then the release gates
  affected by that change.
- Treat product decisions, external provider credentials, and deployment
  availability as explicit dependencies rather than silently substituting
  defaults.
