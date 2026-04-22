package shorturl

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
	"url-shortener/internal/errors"
	"url-shortener/internal/generators"
)

type model struct {
	repository *repository
}

func NewModel(r *repository) *model {
	return &model{repository: r}
}

func (m *model) ResolveShortCode(ctx context.Context, code string) (string, errors.AppError) {
	if code == "" {
		return "", errors.New(400, "Code is missing")
	}

	val, err := m.repository.GetURLCached(ctx, code)
	if err == nil {
		return val, nil
	}

	// Query
	var originalURL string
	var expiresAt *time.Time
	originalURL, expiresAt, err = m.repository.GetURL(code)

	if err == sql.ErrNoRows {
		return "", errors.New(404, "Short URL not found")
	} else if err != nil {
		log.Printf("Database error: %v", err)
		return "", errors.New(500, "Database error")
	}

	// check if expiresAt is not null and in the past (timestamptz)
	if expiresAt != nil && time.Now().After(*expiresAt) {
		return "", errors.New(410, "Short URL has expired")
	}

	// cache
	m.repository.SetURLCached(ctx, code, originalURL)
	return originalURL, nil
}

func (m *model) Shorten(ctx context.Context, originalURL string) (string, errors.AppError) {
	if originalURL == "" {
		return "", errors.New(400, "URL is required")
	}

	shortCode := generators.GenerateShortCode(6)

	err := m.repository.SaveURL(shortCode, originalURL, nil)
	if err != nil {
		return "", errors.New(500, "Failed to save URL")
	}
	return shortCode, nil
}

func (m *model) Remove(ctx context.Context, code string, token string) errors.AppError {
	if code == "" {
		return errors.New(400, "Code is required")
	}

	if token == "" {
		return errors.New(400, "Token is required")
	}

	// get user to verify token and ownership at route /api/get-user?token=xxx
	baseURL := os.Getenv("API_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	resp, err := http.Get(baseURL + "/api/get-user?token=" + token)
	if err != nil {
		return errors.New(500, "Failed to fetch user information")
	}
	defer resp.Body.Close()

	// check user_id from response body and verify ownership of the link
	if resp.StatusCode != 200 {
		return errors.New(resp.StatusCode, "Invalid token")
	}
	var getUserResponse struct {
		UserID string `json:"user_id"`
	}
	err = json.NewDecoder(resp.Body).Decode(&getUserResponse)
	if err != nil {
		return errors.New(500, "Failed to decode user information")
	}
	userId := getUserResponse.UserID

	err = m.repository.RemoveURL(code, userId)
	if err != nil {
		return errors.New(500, "Failed to remove URL")
	}
	return nil
}

func (m *model) GetClickCount(ctx context.Context, code string) (int, errors.AppError) {
	if code == "" {
		return 0, errors.New(400, "Code is missing")
	}

	count, err := m.repository.GetClickCountCached(ctx, code)
	if err == nil {
		return count, nil
	}

	count, err = m.repository.GetClickCount(code)
	if err != nil {
		return 0, errors.New(500, "Failed to get click count")
	}
	m.repository.SetClickCountCached(ctx, code, count)
	return count, nil
}

func (m *model) GetUniqueVisitors(ctx context.Context, code string) (int, errors.AppError) {
	if code == "" {
		return 0, errors.New(400, "Code is missing")
	}

	count, err := m.repository.GetUniqueVisitorsCached(ctx, code)
	if err == nil {
		return count, nil
	}

	count, err = m.repository.GetUniqueVisitors(code)
	if err != nil {
		return 0, errors.New(500, "Failed to get unique visitor count")
	}
	m.repository.SetUniqueVisitorsCached(ctx, code, count)
	return count, nil
}
