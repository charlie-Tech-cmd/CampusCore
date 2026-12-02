package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines the payload stored inside every JWT.
type Claims struct {
	UserID        string `json:"user_id"`
	Role          string `json:"role"`
	InstitutionID int64  `json:"institution_id"`
	TokenType     string `json:"token_type"`

	jwt.RegisteredClaims
}

// Token lifetimes.
const (
	AccessTokenDuration  = 15 * time.Minute
	RefreshTokenDuration = 7 * 24 * time.Hour
)

// Token types.
const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

// jwtSecret loads the signing secret from the environment.
func jwtSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET environment variable is not set")
	}

	return []byte(secret), nil
}

// GenerateAccessToken creates a signed access token.
func GenerateAccessToken(userID, role string, institutionID int64) (string, error) {
	return generateToken(
		userID,
		role,
		institutionID,
		AccessTokenType,
		AccessTokenDuration,
		"",
	)
}

// GenerateAccessTokenForSession creates an access token tied to an active session.
func GenerateAccessTokenForSession(userID, role string, institutionID int64, sessionID string) (string, error) {
	if sessionID == "" {
		return "", errors.New("session ID is required")
	}
	return generateToken(userID, role, institutionID, AccessTokenType, AccessTokenDuration, sessionID)
}

// GenerateRefreshToken creates a signed refresh token.
func GenerateRefreshToken(userID, role string, institutionID int64) (string, error) {
	return generateToken(
		userID,
		role,
		institutionID,
		RefreshTokenType,
		RefreshTokenDuration,
		"",
	)
}

// GenerateRefreshTokenForSession creates a refresh token tied to an active session.
func GenerateRefreshTokenForSession(userID, role string, institutionID int64, sessionID string) (string, error) {
	if sessionID == "" {
		return "", errors.New("session ID is required")
	}
	return generateToken(userID, role, institutionID, RefreshTokenType, RefreshTokenDuration, sessionID)
}

// generateToken creates a signed JWT.
func generateToken(
	userID string,
	role string,
	institutionID int64,
	tokenType string,
	duration time.Duration,
	sessionID string,
) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}
	if institutionID <= 0 {
		return "", errors.New("institution ID must be positive")
	}

	now := time.Now()

	claims := Claims{
		UserID:        userID,
		Role:          role,
		InstitutionID: institutionID,
		TokenType:     tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "CampusCore",
			Subject:   userID,
			ID:        sessionID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(secret)
}

// ValidateAccessToken validates an access token.
func ValidateAccessToken(tokenString string) (*Claims, error) {
	return validateToken(tokenString, AccessTokenType)
}

// ValidateRefreshToken validates a refresh token.
func ValidateRefreshToken(tokenString string) (*Claims, error) {
	return validateToken(tokenString, RefreshTokenType)
}

// validateToken verifies signature, expiration, and token type.
func validateToken(
	tokenString string,
	expectedType string,
) (*Claims, error) {
	secret, err := jwtSecret()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return secret, nil
		},
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	if claims.TokenType != expectedType {
		return nil, errors.New("invalid token type")
	}

	return claims, nil
}
