package jwt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"Unbewohnte/SkilLab/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrTokenExpired error = errors.New("token expired")

type TokenManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	jwt.RegisteredClaims
}

func NewTokenManager(accessSecret, refreshSecret string, accessExpiry, refreshExpiry time.Duration) *TokenManager {
	return &TokenManager{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (tm *TokenManager) GenerateTokens(user *domain.User) (*domain.AuthToken, error) {
	accessClaims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tm.accessExpiry)),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessSigned, err := accessToken.SignedString(tm.accessSecret)
	if err != nil {
		return nil, err
	}

	refreshClaims := &Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tm.refreshExpiry)),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshSigned, err := refreshToken.SignedString(tm.refreshSecret)
	if err != nil {
		return nil, err
	}

	return &domain.AuthToken{
		AccessToken:  accessSigned,
		RefreshToken: refreshSigned,
		TokenType:    "Bearer",
		ExpiresIn:    int64(tm.accessExpiry.Seconds()),
	}, nil
}

func (tm *TokenManager) ValidateAccessToken(tokenString string) (*Claims, error) {
	return tm.parseToken(tokenString, tm.accessSecret)
}

func (tm *TokenManager) ValidateRefreshToken(tokenString string) (*Claims, error) {
	return tm.parseToken(tokenString, tm.refreshSecret)
}

func (tm *TokenManager) parseToken(tokenString string, secret []byte) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (tm *TokenManager) RefreshTokens(refreshToken string) (*domain.AuthToken, error) {
	// Validate the refresh token
	claims, err := tm.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if the token is expired (shouldn't happen since ValidateRefreshToken checks this)
	if time.Now().After(claims.ExpiresAt.Time) {
		return nil, errors.New("refresh token expired")
	}

	// Create a new user object with minimal required fields
	user := &domain.User{
		ID:    claims.UserID,
		Email: claims.Email,
	}

	// Generate new tokens
	newTokens, err := tm.GenerateTokens(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}

	return newTokens, nil
}

func (tm *TokenManager) GetClaimsFromRequest(r *http.Request) (*Claims, error) {
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return nil, err
	}
	return tm.ValidateAccessToken(cookie.Value)
}

func (tm *TokenManager) SetAuthCookies(c *gin.Context, tokens *domain.AuthToken) {
	c.SetCookie(
		"access_token",
		tokens.AccessToken,
		int(tm.accessExpiry.Seconds()),
		"/",
		"",
		false, // Set to true in production (HTTPS only)
		false, // HttpOnly
	)

	c.SetCookie(
		"refresh_token",
		tokens.RefreshToken,
		int(tm.refreshExpiry.Seconds()),
		"/auth/refresh",
		"",
		false,
		false,
	)
}

func (tm *TokenManager) ClearAuthCookies(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/auth/refresh", "", false, true)
}

func (tm *TokenManager) GenerateCSRFToken(userID uuid.UUID) (string, error) {
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tm.accessSecret)
}

func (tm *TokenManager) ValidateCSRFToken(tokenString string, userID uuid.UUID) error {
	claims, err := tm.parseToken(tokenString, tm.accessSecret)
	if err != nil {
		return fmt.Errorf("invalid CSRF token: %w", err)
	}

	// For guest tokens (userID == uuid.Nil), we only validate the token structure
	if userID != uuid.Nil && claims.UserID != userID {
		return errors.New("CSRF token user mismatch")
	}

	return nil
}

// GetCSRFToken is a helper to get the token from context
func (tm *TokenManager) GetCSRFToken() string {
	// This will be set in middleware
	return ""
}

// GeneratePasswordResetToken generates a JWT token for password reset
func (tm *TokenManager) GeneratePasswordResetToken(userID uuid.UUID) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID.String(),
		"typ": "reset",
		"exp": time.Now().Add(1 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tm.accessSecret)
}

// VerifyPasswordResetToken verifies and extracts user ID from reset token
func (tm *TokenManager) VerifyPasswordResetToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return tm.accessSecret, nil
	})

	if err != nil {
		// Check for expiration error
		if strings.Contains(err.Error(), "token is expired") {
			return uuid.Nil, fmt.Errorf("token is expired")
		}
		return uuid.Nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token claims")
	}

	// Verify token type
	if typ, ok := claims["typ"].(string); !ok || typ != "reset" {
		return uuid.Nil, fmt.Errorf("invalid token type")
	}

	// Extract user ID
	sub, ok := claims["sub"].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid user ID in token")
	}

	userID, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	return userID, nil
}
