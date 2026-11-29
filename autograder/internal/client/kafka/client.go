// Package kafka provides a client that sends messages to the Kafka broker.
package kafka

import (
	sarama "github.com/IBM/sarama"
)

// syncProducer is the part of the sarama client the Client uses.
type syncProducer interface {
	// SendMessage sends the message to the broker
	// and returns the partition and the offset it was stored at.
	SendMessage(msg *sarama.ProducerMessage) (int32, int64, error)
}

// Client sends messages to the Kafka broker.
type Client struct {
	// producer sends the messages.
	producer syncProducer
}

// NewClient creates a Client that sends its messages through producer.
func NewClient(producer syncProducer) Client {
	return Client{
		producer: producer,
	}
}
