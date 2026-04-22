package auth

import (
	"time"
	"url-shortener/internal/errors"

	"github.com/gin-gonic/gin"
)

type UserCredential struct {
	Username string
	Password string
}

type User struct {
	ID             string     `json:"id"`
	Username       string     `json:"username"`
	PasswordHash   string     `json:"password_hash"`
	FailedAttempts int        `json:"failed_attempts"`
	LockedUntil    *time.Time `json:"locked_until"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Session struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	Selector     string     `json:"selector"`
	VerifierHash string     `json:"verifier_hash"`
	ExpiresAt    *time.Time `json:"expires_at"`
	RevokedAt    time.Time  `json:"revoked_at,omitempty"`
}

type Controller interface {
	RegisterRoutes(r *gin.Engine, fastLimit gin.HandlerFunc, strictLimit gin.HandlerFunc)
	Login(gctx *gin.Context)
	Register(gctx *gin.Context)
	GetUser(gctx *gin.Context)
}

type Model interface {
	Login(userCredentials UserCredential) (string, errors.AppError)
	Register(userCredentials UserCredential) errors.AppError
	GetUserIdBySessionToken(sessionToken string) (string, errors.AppError)
}

type Repository interface {
	GetUser(username string) (User, error)
	CreateUser(username string, passwordHash string) error
	SetFailedAttempts(username string, failedAttempts int, lockedUntil time.Time) error
	ResetFailedAttempts(username string) error
	CreateSession(userID string, selector string, verifierHash string, expiresAt time.Time) error
	GetUserIdBySessionToken(sessionToken string) (string, error)
}
