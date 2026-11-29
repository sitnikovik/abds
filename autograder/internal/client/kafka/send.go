package kafka

import (
	"fmt"

	sarama "github.com/IBM/sarama"
)

// Send sends the value to the topic.
//
// It returns an error if the producer rejects the message.
func (c Client) Send(
	topic string,
	value string,
) error {
	_, _, err := c.producer.SendMessage(
		&sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.StringEncoder(value),
		},
	)
	if err != nil {
		return fmt.Errorf("send to topic %s: %w", topic, err)
	}
	return nil
}
