package router

import (
	"database/sql"
	"fmt"
	"log"
	"time"
	"url-shortener/internal/auth"
	"url-shortener/internal/shorturl"

	"github.com/gin-gonic/gin"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func rateLimiter(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + c.ClientIP()
		count, err := rdb.Incr(c, key).Result()
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "Redis error"})
			return
		}
		if count == 1 {
			rdb.Expire(c, key, window)
		}
		if count > int64(limit) {
			c.AbortWithStatusJSON(429, gin.H{"error": "Too many requests"})
			return
		}
		c.Next()
	}
}

func StartRouter(r *gin.Engine, db *sql.DB, rdb *redis.Client, ch *amqp091.Channel) {
	strictLimit := rateLimiter(rdb, 5, time.Minute)
	fastLimit := rateLimiter(rdb, 10, time.Minute)

	authRepository := auth.NewRepository(db)
	authModel := auth.NewModel(authRepository)
	authController := auth.NewController(authModel)
	authController.RegisterRoutes(r, fastLimit, strictLimit)

	shortUrlRepository := shorturl.NewRepository(db, rdb)
	shortUrlModel := shorturl.NewModel(shortUrlRepository)
	shortUrlController := shorturl.NewController(shortUrlModel, ch)
	shortUrlController.RegisterRoutes(r, fastLimit, strictLimit)

	fmt.Println("Server starting on :8080...")
	err := r.Run(":8080")
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
