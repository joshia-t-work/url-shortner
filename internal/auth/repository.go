package auth

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) GetUser(username string) (User, error) {
	var user User
	err := r.db.QueryRow(
		"SELECT id, username, password_hash, failed_attempts, locked_until, created_at FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.FailedAttempts, &user.LockedUntil, &user.CreatedAt)
	return user, err
}

func (r *repository) CreateUser(username string, passwordHash string) error {
	_, err := r.db.Exec(
		"INSERT INTO users (username, password_hash) VALUES ($1, $2)",
		username, passwordHash,
	)
	return err
}

func (r *repository) SetFailedAttempts(username string, failedAttempts int, lockedUntil time.Time) error {
	_, err := r.db.Exec(
		"UPDATE users SET failed_attempts = $1, locked_until = $2 WHERE username = $3",
		failedAttempts, lockedUntil, username,
	)
	return err
}

func (r *repository) ResetFailedAttempts(username string) error {
	_, err := r.db.Exec(
		"UPDATE users SET failed_attempts = 0, locked_until = NULL WHERE username = $1",
		username,
	)
	return err
}

func (r *repository) CreateSession(userID string, selector string, verifierHash string, expiresAt time.Time) error {
	_, err := r.db.Exec(
		"INSERT INTO sessions (user_id, selector, verifier_hash, expires_at) VALUES ($1, $2, $3, $4)",
		userID, selector, verifierHash, expiresAt,
	)
	return err
}

func (r *repository) GetUserIdBySessionToken(sessionToken string) (string, error) {
	// split by period to get selector and verifier
	parts := strings.Split(sessionToken, ".")
	if len(parts) != 2 {
		return "", errors.New("invalid token format")
	}
	selector := parts[0]

	var userID string
	err := r.db.QueryRow(
		"SELECT user_id FROM sessions WHERE selector = $1 AND expires_at > NOW() AND revoked_at IS NULL",
		selector,
	).Scan(&userID)
	return userID, err
}
