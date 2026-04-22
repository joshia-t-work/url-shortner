package auth

import (
	"database/sql"
	"log"
	"regexp"
	"time"
	"url-shortener/internal/errors"
	"url-shortener/internal/generators"

	"golang.org/x/crypto/bcrypt"
)

type model struct {
	repository *repository
}

func NewModel(r *repository) *model {
	return &model{repository: r}
}

func (m *model) Login(userCredentials UserCredential) (string, errors.AppError) {
	appErr := validateCredentials(userCredentials)
	if appErr != nil {
		return "", appErr
	}

	user, err := m.repository.GetUser(userCredentials.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New(401, "Invalid credentials")
		} else {
			log.Printf("Database error: %v", err)
			return "", errors.New(500, "Database error")
		}
	}

	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return "", errors.New(403, "Account locked. Try again later.")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(userCredentials.Password))
	if err != nil {
		// Password is wrong, increment failed_attempts
		user.FailedAttempts++
		var lockTime time.Time
		if user.FailedAttempts >= 5 {
			lockTime = time.Now().Add(15 * time.Minute)
		}
		err = m.repository.SetFailedAttempts(user.Username, user.FailedAttempts, lockTime)
		if err != nil {
			log.Printf("Database error: %v", err)
			return "", errors.New(500, "Database error")
		}
		return "", errors.New(401, "Invalid credentials")
	}

	// Password is correct, reset failed_attempts
	err = m.repository.ResetFailedAttempts(user.Username)
	if err != nil {
		log.Printf("Database error: %v", err)
		return "", errors.New(500, "Database error")
	}

	return m.generateSessionToken(user.ID)
}

func (m *model) Register(userCredentials UserCredential) errors.AppError {
	appErr := validateCredentials(userCredentials)
	if appErr != nil {
		return appErr
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userCredentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New(500, "Failed to hash password")
	}

	err = m.repository.CreateUser(userCredentials.Username, string(hashedPassword))
	if err != nil {
		return errors.New(500, "Failed to create user")
	}
	return nil
}

func (m *model) GetUserIdBySessionToken(sessionToken string) (string, errors.AppError) {
	userId, err := m.repository.GetUserIdBySessionToken(sessionToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New(401, "Invalid token")
		} else {
			log.Printf("Database error: %v", err)
			return "", errors.New(500, "Database error")
		}
	}
	return userId, nil
}

func hashToken(token string) (string, error) {
	hashedToken, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedToken), nil
}

func (m *model) generateSessionToken(userId string) (string, errors.AppError) {
	selector := generators.GenerateShortCode(32)
	token := generators.GenerateShortCode(32)
	hashedToken, err := hashToken(token)
	if err != nil {
		return "", errors.New(500, "Failed to hash token")
	}
	expiresAt := time.Now().Add(24 * time.Hour)
	err = m.repository.CreateSession(userId, selector, hashedToken, expiresAt)
	if err != nil {
		return "", errors.New(500, "Failed to create session")
	}
	return selector + "." + token, nil
}

func validateCredentials(userCredentials UserCredential) errors.AppError {
	if userCredentials.Username == "" || userCredentials.Password == "" {
		return errors.New(400, "Username and password are required")
	}
	if len(userCredentials.Password) < 8 {
		return errors.New(400, "Password must be at least 8 characters")
	}
	var isAlphanumeric = regexp.MustCompile(`^[a-zA-Z0-9]*$`).MatchString
	if !isAlphanumeric(userCredentials.Username) {
		return errors.New(400, "Username must be alphanumeric")
	}
	return nil
}
