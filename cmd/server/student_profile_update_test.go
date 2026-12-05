package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"campuscore/internal/api"
	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/observability"
	"campuscore/internal/services"

	_ "github.com/lib/pq"
)

const profileIntegrationDatabaseName = "campuscore_profile_migration_test"

type studentProfileTenantLookup struct {
	ids map[string]int64
}

func (l *studentProfileTenantLookup) FindActiveIDBySlug(slug string) (int64, error) {
	id, ok := l.ids[slug]
	if !ok {
		return 0, fmt.Errorf("unknown test tenant")
	}
	return id, nil
}

type studentProfileServiceSpy struct {
	updateCalls int
	updated     *models.User
}

func (s *studentProfileServiceSpy) RegisterCourse(int64, string, string, string, string) error {
	return nil
}

func (s *studentProfileServiceSpy) GetStudentProfile(int64, string) (*models.User, error) {
	return nil, nil
}

func (s *studentProfileServiceSpy) UpdateStudentProfile(profile *models.User) error {
	s.updateCalls++
	copyOfProfile := *profile
	s.updated = &copyOfProfile
	return nil
}

func newVersionedStudentProfileRouter(
	t *testing.T,
	academicService api.AcademicService,
	tenantIDs map[string]int64,
) (http.Handler, *auth.SessionManager) {
	t.Helper()

	sessions := auth.NewSessionManager()
	authMiddleware := middleware.NewAuthGatekeeper(
		sessions,
		auth.NewMemorySessionRevocationStore(),
	)
	studentHandler := api.NewStudentHandler(academicService, nil)
	router := registerRoutes(
		authMiddleware,
		nil,
		nil,
		studentHandler,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		api.NewRegistrationHandler(nil),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	tenantMiddleware := middleware.NewTenantMiddleware(
		&studentProfileTenantLookup{ids: tenantIDs},
		"campuscore.test",
		"unused",
		"test",
	)

	return composeHTTPHandler(router, tenantMiddleware, observability.NewHTTPMetrics()), sessions
}

func sendVersionedStudentProfileUpdate(
	t *testing.T,
	handler http.Handler,
	sessions *auth.SessionManager,
	userID, role string,
	institutionID int64,
	hostSlug, method, query, body string,
	authenticated bool,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(
		method,
		"/api/v1/student/profile/update"+query,
		strings.NewReader(body),
	)
	request.Host = hostSlug + ".campuscore.test"
	if authenticated {
		token, err := sessions.CreateSession(userID, role, institutionID)
		if err != nil {
			t.Fatalf("create test session: %v", err)
		}
		request.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestVersionedStudentProfileUpdateRouteAuthorization(t *testing.T) {
	t.Run("unauthenticated request is rejected", func(t *testing.T) {
		service := &studentProfileServiceSpy{}
		handler, sessions := newVersionedStudentProfileRouter(
			t,
			service,
			map[string]int64{"north": 1},
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, "", "", 0, "north",
			http.MethodPut, "", `{}`, false,
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
		if service.updateCalls != 0 {
			t.Fatalf("service calls = %d, want 0", service.updateCalls)
		}
	})

	t.Run("non-student roles are rejected", func(t *testing.T) {
		for _, role := range []string{"lecturer", "admin"} {
			t.Run(role, func(t *testing.T) {
				service := &studentProfileServiceSpy{}
				handler, sessions := newVersionedStudentProfileRouter(
					t,
					service,
					map[string]int64{"north": 1},
				)

				response := sendVersionedStudentProfileUpdate(
					t, handler, sessions, "student-a", role, 1, "north",
					http.MethodPut, "", `{}`, true,
				)
				if response.Code != http.StatusForbidden {
					t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
				}
				if service.updateCalls != 0 {
					t.Fatalf("service calls = %d, want 0", service.updateCalls)
				}
			})
		}
	})

	t.Run("session from another known tenant is rejected", func(t *testing.T) {
		service := &studentProfileServiceSpy{}
		handler, sessions := newVersionedStudentProfileRouter(
			t,
			service,
			map[string]int64{"north": 1, "south": 2},
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, "student-a", "student", 1, "south",
			http.MethodPut, "", `{}`, true,
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
		}
		if service.updateCalls != 0 {
			t.Fatalf("service calls = %d, want 0", service.updateCalls)
		}
	})

	t.Run("identity and protected fields are ignored", func(t *testing.T) {
		service := &studentProfileServiceSpy{}
		handler, sessions := newVersionedStudentProfileRouter(
			t,
			service,
			map[string]int64{"north": 1},
		)
		body := `{
			"id":"student-b",
			"user_id":"student-b",
			"institution_id":2,
			"role":"admin",
			"department_id":999,
			"level":500,
			"surname":"Updated",
			"first_name":"Student",
			"middle_name":"M",
			"email":"updated@example.test",
			"phone":"555-0100"
		}`

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, "student-a", "student", 1, "north",
			http.MethodPut, "?id=student-b", body, true,
		)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
		}
		if service.updateCalls != 1 || service.updated == nil {
			t.Fatalf("service update calls = %d, want exactly 1", service.updateCalls)
		}
		if service.updated.ID != "student-a" || service.updated.InstitutionID != 1 {
			t.Fatalf("service received untrusted identity: id=%q institution=%d", service.updated.ID, service.updated.InstitutionID)
		}
		if service.updated.Role != "" || service.updated.DepartmentID != 0 || service.updated.Level != 0 {
			t.Fatalf("service received protected fields: %+v", service.updated)
		}
		if service.updated.Surname != "Updated" ||
			service.updated.FirstName != "Student" ||
			service.updated.MiddleName != "M" ||
			service.updated.Email != "updated@example.test" ||
			service.updated.Phone != "555-0100" {
			t.Fatalf("service received unexpected editable fields: %+v", service.updated)
		}
	})

	t.Run("unsupported method is rejected", func(t *testing.T) {
		service := &studentProfileServiceSpy{}
		handler, sessions := newVersionedStudentProfileRouter(
			t,
			service,
			map[string]int64{"north": 1},
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, "student-a", "student", 1, "north",
			http.MethodGet, "", "", true,
		)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
		}
		if service.updateCalls != 0 {
			t.Fatalf("service calls = %d, want 0", service.updateCalls)
		}
	})
}

func profileIntegrationDSN(t *testing.T) string {
	t.Helper()

	profileDatabase := os.Getenv("CAMPUSCORE_PROFILE_TEST_DATABASE")
	if profileDatabase == "" {
		t.Skip("CAMPUSCORE_PROFILE_TEST_DATABASE is not set")
	}
	if profileDatabase != profileIntegrationDatabaseName {
		t.Fatal("profile integration database name is not the expected dedicated test database")
	}

	baseDSN := os.Getenv("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL")
	if baseDSN == "" {
		t.Fatal("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL is required for the profile integration test")
	}
	parsedURL, err := url.Parse(baseDSN)
	if err != nil ||
		(parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") ||
		parsedURL.Opaque != "" {
		t.Fatal("migration test database URL is invalid")
	}
	host := strings.ToLower(parsedURL.Hostname())
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		t.Fatal("profile integration database host is not allowed")
	}
	if parsedURL.Port() != "5432" {
		t.Fatal("profile integration database must use port 5432")
	}
	baseDatabase := strings.TrimPrefix(parsedURL.Path, "/")
	if baseDatabase == parsedURL.Path ||
		strings.Contains(baseDatabase, "/") ||
		!strings.HasSuffix(baseDatabase, "_migration_test") {
		t.Fatal("base database is not a migration test database")
	}

	parsedURL.Path = "/" + profileIntegrationDatabaseName
	parsedURL.RawPath = ""
	return parsedURL.String()
}

func openProfileIntegrationDatabase(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("postgres", profileIntegrationDSN(t))
	if err != nil {
		t.Fatalf("open profile integration database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close profile integration database: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to profile integration database: %v", err)
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatalf("begin read-only profile database preflight: %v", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			t.Errorf("rollback read-only profile database preflight: %v", err)
		}
	}()

	var currentDatabase string
	if err := tx.QueryRowContext(ctx, `SELECT current_database()`).Scan(&currentDatabase); err != nil {
		t.Fatalf("verify profile integration database identity: %v", err)
	}
	if currentDatabase != profileIntegrationDatabaseName {
		t.Fatal("connected database does not match the dedicated profile integration target")
	}

	var version int
	var dirty bool
	if err := tx.QueryRowContext(ctx, `SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty); err != nil {
		t.Fatalf("verify profile integration schema version: %v", err)
	}
	if version < 17 || dirty {
		t.Fatalf("profile integration schema state is version %d, dirty=%t; want at least version 17 and clean", version, dirty)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("finish read-only profile database preflight: %v", err)
	}

	return db
}

type persistedStudentProfile struct {
	ID            string
	InstitutionID int64
	Surname       string
	FirstName     string
	MiddleName    string
	Email         string
	Phone         string
	Role          string
	DepartmentID  sql.NullInt64
	Level         sql.NullInt64
}

type profileTestInstitution struct {
	id   int64
	slug string
}

func createProfileTestInstitution(t *testing.T, db *sql.DB, nonce, suffix string) profileTestInstitution {
	t.Helper()

	slug := fmt.Sprintf("profile-test-%s-%s", nonce, suffix)
	var institutionID int64
	if err := db.QueryRow(
		`INSERT INTO institutions (slug, name) VALUES ($1, $2) RETURNING id`,
		slug,
		"Profile Test "+suffix,
	).Scan(&institutionID); err != nil {
		t.Fatalf("create profile test institution: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, `DELETE FROM institutions WHERE id = $1`, institutionID); err != nil {
			t.Errorf("delete profile test institution: %v", err)
		}
	})

	return profileTestInstitution{id: institutionID, slug: slug}
}

func createProfileTestStudent(t *testing.T, db *sql.DB, institutionID int64, nonce, suffix string) string {
	t.Helper()

	userID := fmt.Sprintf("profile-%s-%s", nonce, suffix)
	email := fmt.Sprintf("profile-%s-%s@example.test", nonce, suffix)
	if _, err := db.Exec(
		`INSERT INTO users (
			id, institution_id, surname, first_name, middle_name, email, phone,
			password_hash, role, level
		) VALUES ($1, $2, 'Original', 'Student', 'Test', $3, '555-0000', 'test-hash', 'student', 200)`,
		userID,
		institutionID,
		email,
	); err != nil {
		t.Fatalf("create profile test student: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = $1 AND institution_id = $2`, userID, institutionID); err != nil {
			t.Errorf("delete profile test student: %v", err)
		}
	})

	return userID
}

func readPersistedStudentProfile(t *testing.T, db *sql.DB, userID string) persistedStudentProfile {
	t.Helper()

	var profile persistedStudentProfile
	err := db.QueryRow(
		`SELECT id, institution_id, surname, first_name, middle_name, email, phone,
			role, department_id, level
		FROM users
		WHERE id = $1`,
		userID,
	).Scan(
		&profile.ID,
		&profile.InstitutionID,
		&profile.Surname,
		&profile.FirstName,
		&profile.MiddleName,
		&profile.Email,
		&profile.Phone,
		&profile.Role,
		&profile.DepartmentID,
		&profile.Level,
	)
	if err != nil {
		t.Fatalf("read persisted profile state: %v", err)
	}
	return profile
}

func readProfileStates(t *testing.T, db *sql.DB, userIDs ...string) map[string]persistedStudentProfile {
	t.Helper()

	states := make(map[string]persistedStudentProfile, len(userIDs))
	for _, userID := range userIDs {
		states[userID] = readPersistedStudentProfile(t, db, userID)
	}
	return states
}

func assertProfileStatesUnchanged(
	t *testing.T,
	before, after map[string]persistedStudentProfile,
) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("profile rows changed unexpectedly:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

func TestVersionedStudentProfileUpdatePostgresState(t *testing.T) {
	db := openProfileIntegrationDatabase(t)
	nonce := fmt.Sprintf("%x", time.Now().UnixNano())
	institutionA := createProfileTestInstitution(t, db, nonce, "a")
	institutionB := createProfileTestInstitution(t, db, nonce, "b")
	studentA := createProfileTestStudent(t, db, institutionA.id, nonce, "a")
	studentB := createProfileTestStudent(t, db, institutionA.id, nonce, "b")
	studentC := createProfileTestStudent(t, db, institutionB.id, nonce, "c")

	handler, sessions := newVersionedStudentProfileRouter(
		t,
		services.NewAcademicService(db),
		map[string]int64{
			institutionA.slug: institutionA.id,
			institutionB.slug: institutionB.id,
		},
	)
	userIDs := []string{studentA, studentB, studentC}

	t.Run("self update persists editable fields only", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		email := fmt.Sprintf("self-update-%s@example.test", nonce)
		body := fmt.Sprintf(
			`{"surname":"SelfUpdated","first_name":"Student","middle_name":"A","email":%q,"phone":"555-1000"}`,
			email,
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionA.slug,
			http.MethodPut, "", body, true,
		)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
		}

		after := readProfileStates(t, db, userIDs...)
		wantStudent := before[studentA]
		wantStudent.Surname = "SelfUpdated"
		wantStudent.FirstName = "Student"
		wantStudent.MiddleName = "A"
		wantStudent.Email = email
		wantStudent.Phone = "555-1000"
		if !reflect.DeepEqual(after[studentA], wantStudent) {
			t.Fatalf("authenticated student's persisted profile = %+v, want %+v", after[studentA], wantStudent)
		}
		if !reflect.DeepEqual(after[studentB], before[studentB]) ||
			!reflect.DeepEqual(after[studentC], before[studentC]) {
			t.Fatal("self update changed another student's profile")
		}
	})

	t.Run("cross-user identifier injection updates only the authenticated student", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		email := fmt.Sprintf("cross-user-%s@example.test", nonce)
		body := fmt.Sprintf(
			`{"id":%q,"user_id":%q,"surname":"SelfOnly","first_name":"Student","middle_name":"B","email":%q,"phone":"555-2000"}`,
			studentB,
			studentB,
			email,
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionA.slug,
			http.MethodPut, "?id="+url.QueryEscape(studentB), body, true,
		)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
		}

		after := readProfileStates(t, db, userIDs...)
		wantStudent := before[studentA]
		wantStudent.Surname = "SelfOnly"
		wantStudent.FirstName = "Student"
		wantStudent.MiddleName = "B"
		wantStudent.Email = email
		wantStudent.Phone = "555-2000"
		if !reflect.DeepEqual(after[studentA], wantStudent) {
			t.Fatalf("authenticated student's persisted profile = %+v, want %+v", after[studentA], wantStudent)
		}
		if !reflect.DeepEqual(after[studentB], before[studentB]) ||
			!reflect.DeepEqual(after[studentC], before[studentC]) {
			t.Fatal("cross-user identifier injection changed a different student's profile")
		}
	})

	t.Run("cross-institution identifier injection updates only the authenticated student", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		email := fmt.Sprintf("cross-institution-%s@example.test", nonce)
		body := fmt.Sprintf(
			`{"id":%q,"user_id":%q,"institution_id":%d,"surname":"TenantSafe","first_name":"Student","middle_name":"D","email":%q,"phone":"555-2500"}`,
			studentC,
			studentC,
			institutionB.id,
			email,
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionA.slug,
			http.MethodPut, "?id="+url.QueryEscape(studentC), body, true,
		)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
		}

		after := readProfileStates(t, db, userIDs...)
		wantStudent := before[studentA]
		wantStudent.Surname = "TenantSafe"
		wantStudent.FirstName = "Student"
		wantStudent.MiddleName = "D"
		wantStudent.Email = email
		wantStudent.Phone = "555-2500"
		if !reflect.DeepEqual(after[studentA], wantStudent) {
			t.Fatalf("authenticated student's persisted profile = %+v, want %+v", after[studentA], wantStudent)
		}
		if !reflect.DeepEqual(after[studentB], before[studentB]) ||
			!reflect.DeepEqual(after[studentC], before[studentC]) {
			t.Fatal("cross-institution identifier injection changed another student's profile")
		}
	})

	t.Run("protected fields cannot be injected", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		email := fmt.Sprintf("protected-fields-%s@example.test", nonce)
		body := fmt.Sprintf(
			`{"institution_id":%d,"role":"admin","department_id":999999,"level":500,`+
				`"surname":"Protected","first_name":"Student","middle_name":"C","email":%q,"phone":"555-3000"}`,
			institutionB.id,
			email,
		)

		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionA.slug,
			http.MethodPut, "", body, true,
		)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
		}

		after := readProfileStates(t, db, userIDs...)
		wantStudent := before[studentA]
		wantStudent.Surname = "Protected"
		wantStudent.FirstName = "Student"
		wantStudent.MiddleName = "C"
		wantStudent.Email = email
		wantStudent.Phone = "555-3000"
		if !reflect.DeepEqual(after[studentA], wantStudent) {
			t.Fatalf("persisted profile = %+v, want editable fields only: %+v", after[studentA], wantStudent)
		}
		if !reflect.DeepEqual(after[studentB], before[studentB]) ||
			!reflect.DeepEqual(after[studentC], before[studentC]) {
			t.Fatal("protected-field injection changed another student's profile")
		}
	})

	t.Run("unauthenticated request writes nothing", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, "", "", 0, institutionA.slug,
			http.MethodPut, "", `{}`, false,
		)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
		assertProfileStatesUnchanged(t, before, readProfileStates(t, db, userIDs...))
	})

	t.Run("wrong role writes nothing", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "lecturer", institutionA.id, institutionA.slug,
			http.MethodPut, "", `{}`, true,
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
		}
		assertProfileStatesUnchanged(t, before, readProfileStates(t, db, userIDs...))
	})

	t.Run("cross-institution session writes nothing", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionB.slug,
			http.MethodPut, "", `{"surname":"Blocked","first_name":"Student","email":"blocked@example.test","phone":"555-4000"}`, true,
		)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
		}
		assertProfileStatesUnchanged(t, before, readProfileStates(t, db, userIDs...))
	})

	t.Run("unsupported method writes nothing", func(t *testing.T) {
		before := readProfileStates(t, db, userIDs...)
		response := sendVersionedStudentProfileUpdate(
			t, handler, sessions, studentA, "student", institutionA.id, institutionA.slug,
			http.MethodGet, "", "", true,
		)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
		}
		assertProfileStatesUnchanged(t, before, readProfileStates(t, db, userIDs...))
	})
}
