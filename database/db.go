package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq" // This is the driver
	"github.com/redis/go-redis/v9"
)

type ClickEvent struct {
	ShortCode string    `json:"short_code"`
	Timestamp time.Time `json:"timestamp"`
	IP        string    `json:"ip"`
}

type URL struct {
	ID          string    `db:"id"`
	ShortCode   string    `db:"short_code"`
	OriginalURL string    `db:"original_url"`
	CreatedAt   time.Time `db:"created_at"`
	ExpiresAt   time.Time `db:"expires_at"`
}

func ConnectRedis() *redis.Client {
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		addr = "localhost:6399"
	}
	return redis.NewClient(&redis.Options{
		Addr:     addr, // Use the environment variable or default
		Password: "",
		DB:       0,
	})
}

func ConnectDB() (*sql.DB, error) {
	// Note: host is 'db' because that's the service name in docker-compose
	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		// Fallback for your Windows terminal
		connStr = "host=localhost port=5432 user=user password=password dbname=shortener_db sslmode=disable"
	}
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// This actually checks the connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to PostgreSQL!")
	return db, nil
}
