package main

import (
	"encoding/json"
	"fmt"
	"log"
	"url-shortener/database"
	"url-shortener/internal/auth"
	"url-shortener/internal/shorturl"
	"url-shortener/messaging"

	"github.com/rabbitmq/amqp091-go"
)

func main() {
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Could not connect to DB:", err)
	}
	defer db.Close()

	conn, ch, err := messaging.InitRabbitMQ()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	defer ch.Close()

	shortUrlRepo := shorturl.NewRepository(db, nil)
	authRepo := auth.NewRepository(db)

	forever := make(chan bool)

	go handleClick(ch, shortUrlRepo)
	go handleTakeOwnership(ch, shortUrlRepo, authRepo)

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func handleClick(ch *amqp091.Channel, shortUrlRepo shorturl.Repository) {
	// worker/main.go snippet
	msgs, err := ch.Consume(
		"click_queue",
		"",    // consumer
		false, // auto-ack (tells RabbitMQ "I got it, delete it now")
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)

	if err != nil {
		log.Fatal("Failed to register a consumer:", err)
	}

	for d := range msgs {
		var event messaging.ClickEvent
		json.Unmarshal(d.Body, &event)

		err := shortUrlRepo.IncrementClick(event.ShortCode, event.Timestamp, event.IP)

		if err != nil {
			log.Println("Failed to save click:", err)
			d.Nack(false, true)
			continue
		}

		fmt.Printf("Logged click for %s\n", event.ShortCode)
		d.Ack(false)
	}
}

func handleTakeOwnership(ch *amqp091.Channel, shortUrlRepo shorturl.Repository, authRepo auth.Repository) {
	msgs, err := ch.Consume(
		"take_ownership_queue",
		"",    // consumer
		false, // auto-ack (tells RabbitMQ "I got it, delete it now")
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)

	if err != nil {
		log.Fatal("Failed to register a consumer:", err)
	}

	for d := range msgs {
		var event messaging.TakeOwnershipEvent
		json.Unmarshal(d.Body, &event)

		userID, err := authRepo.GetUserIdBySessionToken(event.Token)
		if err != nil {
			log.Println("Failed to get user from token:", err)
			d.Nack(false, true)
			continue
		}
		err = shortUrlRepo.TryOwnLink(userID, event.ShortCode)
		if err != nil {
			log.Println("Failed to take ownership:", err)
			d.Nack(false, true)
			continue
		}

		fmt.Printf("Take ownership for %s\n", event.ShortCode)
		d.Ack(false)
	}
}
