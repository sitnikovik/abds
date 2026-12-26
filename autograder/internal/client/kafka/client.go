// Package kafka provides a client that sends messages to the Kafka broker and reads the lags of the consumer groups.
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

// lagSource is the part of the sarama client the Client reads the offsets through.
type lagSource interface {
	// Partitions returns the ids of the partitions of the topic.
	Partitions(topic string) ([]int32, error)
	// Committed returns the offset the group reads next from
	// for every partition of the topic, or a negative offset when the group has no commit for the partition.
	Committed(group string, topic string, partitions []int32) (map[int32]int64, error)
	// End returns the offset of the next message the partition receives.
	End(topic string, partition int32) (int64, error)
}

// Client sends messages to the Kafka broker and reads the lags of the consumer groups.
type Client struct {
	// producer sends the messages.
	producer syncProducer
	// lag reads the offsets of the consumer groups.
	lag lagSource
}

// NewClient creates a Client that sends its messages through producer and reads the offsets through lag.
func NewClient(producer syncProducer, lag lagSource) Client {
	return Client{
		producer: producer,
		lag:      lag,
	}
}
