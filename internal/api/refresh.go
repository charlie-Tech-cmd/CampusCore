package api

import (
	"encoding/json"
	"log"
	"net/http"

	"campuscore/internal/auth"
	"campuscore/internal/middleware"
)

// RefreshHandler issues a new access token from a valid refresh token.
type RefreshHandler struct {
	revocationStore auth.SessionRevocationStore
}

// NewRefreshHandler creates a refresh handler.
func NewRefreshHandler(revocationStore auth.SessionRevocationStore) *RefreshHandler {
	return &RefreshHandler{revocationStore: revocationStore}
}

// RefreshRequest represents the incoming refresh token payload.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshResponse represents the outgoing access token payload.
type RefreshResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// RefreshToken validates a refresh token and issues a new access token.
func (h *RefreshHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	var req RefreshRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid request payload",
		})
		return
	}

	claims, err := auth.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid or expired refresh token",
		})
		return
	}
	if institutionID := middleware.CurrentInstitutionID(r); institutionID <= 0 || institutionID != claims.InstitutionID {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}
	if claims.ID == "" {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}
	if h.revocationStore == nil {
		http.Error(w, "refresh token validation unavailable", http.StatusServiceUnavailable)
		return
	}
	revoked, err := h.revocationStore.IsSessionRevoked(r.Context(), claims.ID)
	if err != nil {
		log.Printf("refresh session revocation lookup failed: %v", err)
		http.Error(w, "unable to validate refresh token", http.StatusServiceUnavailable)
		return
	}
	if revoked {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	accessToken, err := auth.GenerateAccessTokenForSession(
		claims.UserID,
		claims.Role,
		claims.InstitutionID,
		claims.ID,
	)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "Failed to generate access token",
		})
		return
	}

	response := RefreshResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(auth.AccessTokenDuration.Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}
