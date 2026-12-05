package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
	"campuscore/internal/tenant"
)

func userProfileRequest(method, body, userID, role string) *http.Request {
	req := httptest.NewRequest(method, "/students/profile?id=ATTACKER", strings.NewReader(body))
	if userID != "" {
		ctx := context.WithValue(
			req.Context(),
			middleware.UserContextKey,
			&auth.Session{UserID: userID, Role: role, InstitutionID: 1},
		)
		ctx = tenant.WithInstitutionID(ctx, 1)
		req = req.WithContext(ctx)
	}
	return req
}

func TestGetProfileUsesAuthenticatedUserID(t *testing.T) {
	var requestedID string
	var requestedInstitutionID int64
	repo := &mockUserRepository{
		getProfileFunc: func(institutionID int64, id string) (*models.User, error) {
			requestedID = id
			requestedInstitutionID = institutionID
			return &models.User{ID: id}, nil
		},
	}
	handler := NewUserHandler(services.NewUserService(repo))
	rec := httptest.NewRecorder()

	handler.GetProfile(rec, userProfileRequest(http.MethodGet, "", "STU001", "student"))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if requestedID != "STU001" {
		t.Fatalf("expected authenticated user ID STU001, got %q", requestedID)
	}
	if requestedInstitutionID != 1 {
		t.Fatalf("expected institution ID 1, got %d", requestedInstitutionID)
	}
}

func TestGetProfileUsesRequestInstitutionContext(t *testing.T) {
	var requestedInstitutionID int64
	repo := &mockUserRepository{
		getProfileFunc: func(institutionID int64, id string) (*models.User, error) {
			requestedInstitutionID = institutionID
			return &models.User{ID: id, InstitutionID: institutionID}, nil
		},
	}
	handler := NewUserHandler(services.NewUserService(repo))
	req := httptest.NewRequest(http.MethodGet, "/students/profile?id=OTHER", nil)
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: "STU001", Role: "student", InstitutionID: 2},
	)
	ctx = tenant.WithInstitutionID(ctx, 2)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	handler.GetProfile(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if requestedInstitutionID != 2 {
		t.Fatalf("expected institution ID 2, got %d", requestedInstitutionID)
	}
}

func TestUpdateProfileIgnoresCallerSuppliedIdentityAndPermissions(t *testing.T) {
	var updated *models.User
	repo := &mockUserRepository{
		updateProfileFunc: func(user *models.User) error {
			updated = user
			return nil
		},
	}
	handler := NewUserHandler(services.NewUserService(repo))
	body := `{
		"id":"ATTACKER",
		"surname":"Student",
		"first_name":"Sam",
		"email":"sam@example.test",
		"phone":"555-0100",
		"role":"admin",
		"department_id":99,
		"level":500
	}`
	rec := httptest.NewRecorder()

	handler.UpdateProfile(
		rec,
		userProfileRequest(http.MethodPut, body, "STU001", "student"),
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if updated == nil {
		t.Fatal("expected profile update")
	}
	if updated.ID != "STU001" {
		t.Fatalf("expected authenticated user ID STU001, got %q", updated.ID)
	}
	if updated.Role != "" || updated.DepartmentID != 0 || updated.Level != 0 {
		t.Fatalf("request changed protected profile fields: %+v", updated)
	}
	if updated.Surname != "Student" || updated.FirstName != "Sam" ||
		updated.Email != "sam@example.test" || updated.Phone != "555-0100" {
		t.Fatalf("editable profile fields were not applied: %+v", updated)
	}
	if updated.InstitutionID != 1 {
		t.Fatalf("expected institution ID 1, got %d", updated.InstitutionID)
	}
}

func TestProfileHandlersRequireAuthenticatedUser(t *testing.T) {
	handler := NewUserHandler(services.NewUserService(&mockUserRepository{}))

	for _, test := range []struct {
		name    string
		method  string
		handler http.HandlerFunc
	}{
		{name: "get", method: http.MethodGet, handler: handler.GetProfile},
		{name: "update", method: http.MethodPut, handler: handler.UpdateProfile},
	} {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			test.handler(rec, userProfileRequest(test.method, `{}`, "", ""))
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
			}
		})
	}
}
