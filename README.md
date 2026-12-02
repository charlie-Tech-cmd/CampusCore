# CampusCore

CampusCore is a modular School Management System (SMS) backend built with Go for higher education institutions. It follows a layered architecture with clear separation of concerns, making the codebase scalable, maintainable, and easy to extend.

 **Status:** Under active development. Core authentication, academic, and infrastructure modules are implemented, with additional administrative services and frontend applications planned.

---

## Features

### Authentication & Authorization

- JWT authentication
- Refresh token support
- Role-Based Access Control (RBAC)
- User registration and profile management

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

### In Progess

- Payment and financial management
- Clearance workflow
- Library management
- Hostel management
- Real-time notifications
- Student, Lecturer, and Admin frontend applications

---

## Technology Stack

| Category | Technology |
|----------|------------|
| Language | Go 1.22+ |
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

Admission applications are stored by institution. `POST /admission/apply` accepts public applications; listing, application details, review decisions, and enrollment linking require an authenticated administrator. Review decisions are transactional and recorded with the acting user's ID and decision note. Enrollment links an approved application to an existing student account only when the institution and normalized email match, rather than creating a second student record.

The current admissions workflow does not yet include document storage, applicant offer acceptance, email-based account activation, or automatic student account creation. Those require a configured document-storage and email/identity recovery flow.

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

- Go 1.22 or later
- PostgreSQL
- Docker (optional)

### Clone the Repository

```bash
git clone https://github.com/charlie-Tech-cmd/CampusCore.git
cd CampusCore
go mod download
```

### Configure Environment

Create a `.env` file in the project root.

```env
PORT=8080
DB_SOURCE=postgresql://username:password@localhost:5432/campuscore?sslmode=disable
JWT_SECRET=your_super_secret_key
```

### Run the Application

```bash
go run ./cmd/server
```

### Run Tests

```bash
go test ./...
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

- [ ] Payment & Financial Management
- [ ] Clearance Management
- [ ] Library Management
- [ ] Hostel Management
- [ ] Real-time Notifications
- [ ] Swagger / OpenAPI Documentation
- [ ] Continuous Deployment (CD)
- [ ] Student Portal
- [ ] Lecturer Portal
- [ ] Admin Dashboard

---

## Development Status

CampusCore is actively evolving into a comprehensive academic management platform.

Recent milestones include:

- JWT authentication with refresh token support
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