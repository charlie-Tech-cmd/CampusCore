package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"campuscore/internal/auth"
)

const (
	UserIDContextKey   contextKey = "user_id"
	UserRoleContextKey contextKey = "user_role"
)

// JWTAuth validates JWT Bearer tokens.
func JWTAuth(revocationStore auth.SessionRevocationStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Invalid Authorization header", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := auth.ValidateAccessToken(token)
		if err != nil {
			log.Printf("JWT validation failed: %v", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if claims.ID == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if revocationStore == nil {
			http.Error(w, "session validation unavailable", http.StatusServiceUnavailable)
			return
		}
		revoked, err := revocationStore.IsSessionRevoked(r.Context(), claims.ID)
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
	})
}

func CurrentUserID(r *http.Request) string {
	session, ok := r.Context().Value(UserContextKey).(*auth.Session)
	if !ok || session == nil {
		return ""
	}

	return session.UserID
}

func CurrentUserRole(r *http.Request) string {
	session, ok := r.Context().Value(UserContextKey).(*auth.Session)
	if !ok || session == nil {
		return ""
	}
	return session.Role
}
