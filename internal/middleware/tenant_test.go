package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"campuscore/internal/tenant"
)

type tenantLookupStub struct {
	id    int64
	err   error
	slug  string
	calls int
}

func (s *tenantLookupStub) FindActiveIDBySlug(slug string) (int64, error) {
	s.calls++
	s.slug = slug
	return s.id, s.err
}

func TestTenantMiddlewareResolvesTenantFromHost(t *testing.T) {
	lookup := &tenantLookupStub{id: 42}
	middleware := NewTenantMiddleware(
		lookup,
		"campuscore.test",
		"campuscore-demo-university",
		"development",
	)
	handler := middleware.Resolve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := tenant.InstitutionID(r.Context())
		if !ok || id != 42 {
			t.Errorf("expected tenant ID 42 in request context, got %d (present: %t)", id, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/courses", nil)
	req.Host = "north-campus.campuscore.test:8080"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if lookup.slug != "north-campus" {
		t.Fatalf("expected tenant slug north-campus, got %q", lookup.slug)
	}
	if lookup.calls != 1 {
		t.Fatalf("expected one tenant lookup, got %d", lookup.calls)
	}
}

func TestTenantMiddlewareRejectsUnknownHost(t *testing.T) {
	lookup := &tenantLookupStub{id: 42}
	middleware := NewTenantMiddleware(
		lookup,
		"campuscore.test",
		"campuscore-demo-university",
		"production",
	)
	handler := middleware.Resolve(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler should not be called for an unrecognized host")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/courses", nil)
	req.Host = "campuscore.test"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
	if lookup.calls != 0 {
		t.Fatalf("expected no lookup for production apex, got %d", lookup.calls)
	}
}

func TestTenantMiddlewareReturnsServiceUnavailableOnLookupFailure(t *testing.T) {
	lookup := &tenantLookupStub{err: errors.New("database unavailable")}
	middleware := NewTenantMiddleware(
		lookup,
		"campuscore.test",
		"campuscore-demo-university",
		"production",
	)
	handler := middleware.Resolve(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler should not be called when tenant lookup fails")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/courses", nil)
	req.Host = "north-campus.campuscore.test"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestTenantMiddlewareUsesDefaultTenantOnDevelopmentApex(t *testing.T) {
	lookup := &tenantLookupStub{id: 42}
	middleware := NewTenantMiddleware(
		lookup,
		"localhost",
		"campuscore-demo-university",
		"development",
	)
	handler := middleware.Resolve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := tenant.InstitutionID(r.Context())
		if !ok || id != 42 {
			t.Errorf("expected tenant ID 42 in request context, got %d (present: %t)", id, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/courses", nil)
	req.Host = "localhost:8080"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if lookup.slug != "campuscore-demo-university" {
		t.Fatalf("expected configured default slug, got %q", lookup.slug)
	}
}

func TestTenantMiddlewareLeavesOperationalEndpointsUnscoped(t *testing.T) {
	lookup := &tenantLookupStub{id: 42}
	middleware := NewTenantMiddleware(
		lookup,
		"campuscore.test",
		"campuscore-demo-university",
		"production",
	)

	for _, path := range []string{"/health", "/readyz", "/metrics"} {
		t.Run(path, func(t *testing.T) {
			handler := middleware.Resolve(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Host = "campuscore.test"
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
			}
		})
	}

	if lookup.calls != 0 {
		t.Fatalf("operational endpoints made %d tenant lookups, want 0", lookup.calls)
	}
}
