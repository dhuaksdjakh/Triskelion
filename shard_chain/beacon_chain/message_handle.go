package main

import (
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

func sendCrossShardMessage(message amqp.Delivery, ch *amqp.Channel) error {

	err := ch.Publish(
		exchangeName,
		"shard2",
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        message.Body,
		})
	if err != nil {
		return fmt.Errorf("Failed to publish a message: %v", err)
	}

	log.Printf("Sent message: %s", message)
	return nil
}
