package messaging

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

func InitRabbitMQ() (*amqp091.Connection, *amqp091.Channel, error) {
	url := os.Getenv("RABBIT_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, err
	}

	// Declare the queue to make sure it exists
	args := make(amqp091.Table)
	args["x-dead-letter-exchange"] = "dlx_exchange" // Send failed messages here
	args["x-message-ttl"] = 60000
	_, err = ch.QueueDeclare("click_queue", true, false, false, false, args)
	if err != nil {
		return nil, nil, err
	}
	_, err = ch.QueueDeclare("take_ownership_queue", true, false, false, false, args)
	if err != nil {
		return nil, nil, err
	}
	return conn, ch, err
}

func PublishClick(ch *amqp091.Channel, code string, ip string) error {
	event := ClickEvent{
		ShortCode: code,
		Timestamp: time.Now(),
		IP:        ip,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// Context allows us to set a timeout so the app doesn't hang
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return ch.PublishWithContext(ctx,
		"",            // exchange
		"click_queue", // routing key (queue name)
		false,         // mandatory
		false,         // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}

func PublishTakeOwnership(ch *amqp091.Channel, code string, token string) error {
	event := TakeOwnershipEvent{
		ShortCode: code,
		Timestamp: time.Now(),
		Token:     token,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// Context allows us to set a timeout so the app doesn't hang
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return ch.PublishWithContext(ctx,
		"",                     // exchange
		"take_ownership_queue", // routing key (queue name)
		false,                  // mandatory
		false,                  // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}
