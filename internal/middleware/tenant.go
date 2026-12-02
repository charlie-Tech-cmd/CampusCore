package middleware

import (
	"log"
	"net"
	"net/http"
	"strings"

	"campuscore/internal/models"
	"campuscore/internal/tenant"
)

type tenantLookup interface {
	FindActiveIDBySlug(slug string) (int64, error)
}

type TenantMiddleware struct {
	institutions tenantLookup
	baseDomain   string
	defaultSlug  string
	environment  string
}

func NewTenantMiddleware(
	institutions models.InstitutionRepository,
	baseDomain, defaultSlug, environment string,
) *TenantMiddleware {
	return &TenantMiddleware{
		institutions: institutions,
		baseDomain:   strings.Trim(strings.ToLower(baseDomain), "."),
		defaultSlug:  strings.ToLower(defaultSlug),
		environment:  strings.ToLower(environment),
	}
}

func (m *TenantMiddleware) Resolve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/health" ||
			r.URL.Path == "/readyz" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}

		slug, ok := m.slugFromHost(r.Host)
		if !ok {
			http.NotFound(w, r)
			return
		}

		institutionID, err := m.institutions.FindActiveIDBySlug(slug)
		if err != nil {
			log.Printf("tenant resolution failed for slug %q: %v", slug, err)
			http.Error(w, "Tenant resolution unavailable", http.StatusServiceUnavailable)
			return
		}

		ctx := tenant.WithInstitutionID(r.Context(), institutionID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *TenantMiddleware) slugFromHost(host string) (string, bool) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}

	if host == m.baseDomain {
		if m.environment == "production" {
			return "", false
		}
		return m.defaultSlug, true
	}

	suffix := "." + m.baseDomain
	if !strings.HasSuffix(host, suffix) {
		return "", false
	}

	slug := strings.TrimSuffix(host, suffix)
	if slug == "" || strings.Contains(slug, ".") || slug == "www" {
		return "", false
	}
	return slug, true
}

func CurrentInstitutionID(r *http.Request) int64 {
	id, ok := tenant.InstitutionID(r.Context())
	if !ok {
		return 0
	}
	return id
}
