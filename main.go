package main

import (
	"log"
	"url-shortener/database"
	"url-shortener/messaging"

	"url-shortener/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Could not connect to DB:", err)
	}
	defer db.Close()

	rdb := database.ConnectRedis()
	if rdb == nil {
		log.Fatal("Could not connect to Redis")
	}
	defer rdb.Close()

	conn, ch, err := messaging.InitRabbitMQ()
	if err != nil {
		log.Fatal("RabbitMQ failed:", err)
	}
	defer conn.Close()
	defer ch.Close()

	router.StartRouter(gin.Default(), db, rdb, ch)
}
