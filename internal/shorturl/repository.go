package shorturl

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type repository struct {
	db  *sql.DB
	rdb *redis.Client
}

func NewRepository(db *sql.DB, rdb *redis.Client) *repository {
	return &repository{db: db, rdb: rdb}
}

func (r *repository) GetURL(code string) (string, *time.Time, error) {
	var url string
	var expiresAt *time.Time
	err := r.db.QueryRow(
		"SELECT original_url, expires_at FROM urls WHERE short_code = $1",
		code,
	).Scan(&url, &expiresAt)

	return url, expiresAt, err
}

func (r *repository) SaveURL(code string, originalURL string, expiresAt *time.Time) error {
	query := `INSERT INTO urls (short_code, original_url, expires_at) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(query, code, originalURL, expiresAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *repository) RemoveURL(code string, userID string) error {
	_, err := r.db.Exec("DELETE FROM urls WHERE short_code = $1 AND user_id = $2", code, userID)
	return err
}

func (r *repository) GetURLCached(ctx context.Context, code string) (string, error) {
	val, err := r.rdb.Get(ctx, code).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

func (r *repository) SetURLCached(ctx context.Context, code string, url string) error {
	return r.rdb.Set(ctx, code, url, 24*time.Hour).Err()
}

func (r *repository) IncrementClick(code string, timestamp time.Time, ip string) error {
	_, err := r.db.Exec("INSERT INTO clicks (short_code, timestamp, ip) VALUES ($1, $2, $3)",
		code, timestamp, ip)
	return err
}

func (r *repository) GetClickCount(code string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM clicks WHERE short_code = $1", code).Scan(&count)
	return count, err
}

func (r *repository) GetClickCountCached(ctx context.Context, code string) (int, error) {
	val, err := r.rdb.Get(ctx, "click_count:"+code).Result()
	if err != nil {
		return 0, err
	}
	count, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *repository) SetClickCountCached(ctx context.Context, code string, count int) error {
	return r.rdb.Set(ctx, "click_count:"+code, strconv.Itoa(count), 24*time.Hour).Err()
}

func (r *repository) GetUniqueVisitors(code string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(DISTINCT ip) FROM clicks WHERE short_code = $1", code).Scan(&count)
	return count, err
}

func (r *repository) GetUniqueVisitorsCached(ctx context.Context, code string) (int, error) {
	val, err := r.rdb.Get(ctx, "unique_visitors:"+code).Result()
	if err != nil {
		return 0, err
	}
	count, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *repository) SetUniqueVisitorsCached(ctx context.Context, code string, count int) error {
	return r.rdb.Set(ctx, "unique_visitors:"+code, strconv.Itoa(count), 24*time.Hour).Err()
}

func (r *repository) TryOwnLink(userID string, code string) error {
	_, err := r.db.Exec(
		"INSERT INTO link_ownership (user_id, short_code) VALUES ($1, $2) ON CONFLICT DO NOTHING",
		userID, code,
	)
	return err
}
