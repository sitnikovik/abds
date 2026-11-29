package kafka

import (
	"fmt"

	sarama "github.com/IBM/sarama"
)

// Open creates a Client connected to the Kafka broker at addr.
//
// The connection is established eagerly, so Open fails when the broker is unreachable.
func Open(addr string) (Client, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	producer, err := sarama.NewSyncProducer(
		[]string{
			addr,
		},
		config,
	)
	if err != nil {
		return Client{}, fmt.Errorf("open producer: %w", err)
	}
	return NewClient(producer), nil
}
