package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/models"
)

// AuthHandler coordinates network data transitions for system access controls.
type AuthHandler struct {
	userRepo        models.UserRepository
	sessionMgr      *auth.SessionManager
	revocationStore auth.SessionRevocationStore
	cookieSecure    bool
}

// NewAuthHandler instantiates our authentication endpoint controller.
func NewAuthHandler(
	ur models.UserRepository,
	sm *auth.SessionManager,
	revocationStore auth.SessionRevocationStore,
	cookieSecure ...bool,
) *AuthHandler {
	secure := true
	if len(cookieSecure) > 0 {
		secure = cookieSecure[0]
	}

	return &AuthHandler{
		userRepo:        ur,
		sessionMgr:      sm,
		revocationStore: revocationStore,
		cookieSecure:    secure,
	}
}

// LoginRequest defines the expected JSON payload.
type LoginRequest struct {
	ID       string `json:"id"` // Matric Number or Staff ID
	Password string `json:"password"`
}

// RegisterResponse defines the response returned after a successful registration.
type RegisterResponse struct {
	Message string `json:"message"`
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
}

// Login authenticates a user and issues both a session cookie and JWT.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// Only POST is allowed.
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte(`{"error": "Method not allowed. Use POST."}`))
		return
	}
	// Decode request.
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "Invalid request payload syntax."}`))
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	if institutionID <= 0 {
		http.Error(w, "institution context is required", http.StatusNotFound)
		return
	}

	// Lookup user within the institution selected by the request host.
	user, err := h.userRepo.FindByEmail(institutionID, req.ID)
	if err != nil {
		user, err = h.userRepo.FindByID(institutionID, req.ID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error": "Invalid identification numbers or password signature."}`))
			return
		}
	}

	if !user.IsActive {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "Invalid identification numbers or password signature."}`))
		return
	}

	// Verify password.
	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "Invalid identification numbers or password signature."}`))
		return
	}
	// Create session.
	sessionToken, err := h.sessionMgr.CreateSession(user.ID, string(user.Role), institutionID)
	if err != nil {
		http.Error(w, `{"error":"Failed to safely issue tracking session parameters."}`, http.StatusInternalServerError)
		return
	}

	// Create JWT.
	accessToken, err := auth.GenerateAccessTokenForSession(
		user.ID,
		string(user.Role),
		institutionID,
		sessionToken,
	)

	if err != nil {
		h.sessionMgr.RevokeSession(sessionToken)
		log.Printf("GenerateAccessToken failed: %v", err)

		http.Error(
			w,
			`{"error": "Failed to generate access token."}`,
			http.StatusInternalServerError,
		)
		return
	}
	refreshToken, err := auth.GenerateRefreshTokenForSession(
		user.ID,
		string(user.Role),
		institutionID,
		sessionToken,
	)
	if err != nil {
		h.sessionMgr.RevokeSession(sessionToken)
		log.Printf("GenerateRefreshToken failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "Failed to generate refresh token."}`))
		return
	}

	// Update login timestamp.
	_ = h.userRepo.UpdateLastLogin(institutionID, user.ID)

	// Set session cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		Expires:  time.Now().Add(5 * time.Minute),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	})

	// Return JWT.
	response := map[string]any{
		"message":       "Authorization successful.",
		"role":          string(user.Role),
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(auth.AccessTokenDuration.Seconds()),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "Failed to encode response."}`))
		return
	}
}

// Register is retained for compatibility while student creation is admissions-only.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}
	writeJSON(w, http.StatusGone, map[string]string{
		"error": "public student registration is disabled; submit an admission application instead",
	})
}

// Logout revokes the current session.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	session, ok := r.Context().Value(middleware.UserContextKey).(*auth.Session)
	if !ok || session == nil || session.SessionID == "" {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if h.revocationStore == nil {
		http.Error(w, "session revocation unavailable", http.StatusServiceUnavailable)
		return
	}
	if err := h.revocationStore.RevokeSession(
		r.Context(),
		session.SessionID,
		time.Now().Add(auth.RefreshTokenDuration),
	); err != nil {
		log.Printf("session revocation failed: %v", err)
		http.Error(w, "failed to revoke session", http.StatusInternalServerError)
		return
	}
	h.sessionMgr.RevokeSession(session.SessionID)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "Session tracking token revoked successfully. Disconnected.",
	})
}

// Me returns the currently authenticated user's profile.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	sessionVal := r.Context().Value(middleware.UserContextKey)
	if sessionVal == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "Unauthorized"}`))
		return
	}

	session := sessionVal.(*auth.Session)

	user, err := h.userRepo.FindByID(session.InstitutionID, session.UserID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error": "User not found"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(user)
}
