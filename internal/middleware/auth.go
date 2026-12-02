package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"campuscore/internal/auth"
	"campuscore/internal/models"
)

// contextKey defines a custom, unexported type to prevent namespace collisions in request context.
type contextKey string

const (
	UserContextKey contextKey = "user_session"
)

// AuthGatekeeper wraps our route processing to enforce global identity authorization.
type AuthGatekeeper struct {
	sessionMgr      *auth.SessionManager
	revocationStore auth.SessionRevocationStore
}

// NewAuthGatekeeper instantiates our gateway structure with the session engine handle.
func NewAuthGatekeeper(sm *auth.SessionManager, revocationStore auth.SessionRevocationStore) *AuthGatekeeper {
	return &AuthGatekeeper{
		sessionMgr:      sm,
		revocationStore: revocationStore,
	}
}

// Authenticate supports BOTH Session Cookies and JWT Bearer authentication.
func (ag *AuthGatekeeper) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ----------------------------------------------------
		// 1. Try Session Cookie Authentication
		// ----------------------------------------------------
		if cookie, err := r.Cookie("session_token"); err == nil {

			session, err := ag.sessionMgr.ValidateSession(cookie.Value)
			if err == nil {
				if ag.revocationStore == nil {
					http.Error(w, "session validation unavailable", http.StatusServiceUnavailable)
					return
				}
				revoked, err := ag.revocationStore.IsSessionRevoked(r.Context(), session.SessionID)
				if err != nil {
					log.Printf("session revocation lookup failed: %v", err)
					http.Error(w, "unable to validate session", http.StatusServiceUnavailable)
					return
				}
				if revoked {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				if tenantID := CurrentInstitutionID(r); tenantID == 0 || tenantID != session.InstitutionID {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
				ctx := context.WithValue(r.Context(), UserContextKey, session)
				ctx = context.WithValue(ctx, UserIDContextKey, session.UserID)
				ctx = context.WithValue(ctx, UserRoleContextKey, session.Role)

				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}

		// ----------------------------------------------------
		// 2. Try JWT Authentication
		// ----------------------------------------------------
		authHeader := r.Header.Get("Authorization")

		if strings.HasPrefix(authHeader, "Bearer ") {

			token := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := auth.ValidateAccessToken(token)
			if err == nil {
				if claims.ID == "" {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				if ag.revocationStore == nil {
					http.Error(w, "session validation unavailable", http.StatusServiceUnavailable)
					return
				}
				revoked, err := ag.revocationStore.IsSessionRevoked(r.Context(), claims.ID)
				if err != nil {
					log.Printf("session revocation lookup failed: %v", err)
					http.Error(w, "unable to validate session", http.StatusServiceUnavailable)
					return
				}
				if revoked {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				if tenantID := CurrentInstitutionID(r); tenantID == 0 || tenantID != claims.InstitutionID {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}

				session := &auth.Session{
					UserID:        claims.UserID,
					Role:          claims.Role,
					InstitutionID: claims.InstitutionID,
					SessionID:     claims.ID,
				}
				ctx := context.WithValue(r.Context(), UserContextKey, session)
				ctx = context.WithValue(ctx, UserIDContextKey, claims.UserID)
				ctx = context.WithValue(ctx, UserRoleContextKey, claims.Role)

				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			log.Printf("JWT validation failed: %v", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return

		}
		// ----------------------------------------------------
		// 3. Authentication Failed
		// ----------------------------------------------------
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		_, _ = w.Write([]byte(`{"error":"authentication required"}`))
	})
}

// RequireRole guards access by evaluating if the active session matches allowed access levels.
func (ag *AuthGatekeeper) RequireRole(allowedRoles ...models.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			sessionVal := r.Context().Value(UserContextKey)
			if sessionVal == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			session := sessionVal.(*auth.Session)

			for _, role := range allowedRoles {
				if string(role) == session.Role {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, "Forbidden", http.StatusForbidden)
		})
	}
}
