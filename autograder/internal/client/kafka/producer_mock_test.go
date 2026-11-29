package kafka_test

import (
	"errors"

	sarama "github.com/IBM/sarama"
)

// Producer is a fake sarama producer that records the sent messages.
type Producer struct {
	// err is returned by every send when it is not nil.
	err error
	// topics holds the sent values by their topics.
	topics map[string][]string
}

// NewProducer creates a Producer that returns err from every send.
func NewProducer(err error) *Producer {
	return &Producer{
		err:    err,
		topics: make(map[string][]string),
	}
}

// SendMessage records the message and returns the error the fake was created with.
func (p *Producer) SendMessage(msg *sarama.ProducerMessage) (int32, int64, error) {
	if p.err != nil {
		return 0, 0, p.err
	}
	value, ok := msg.Value.(sarama.StringEncoder)
	if !ok {
		return 0, 0, errors.New("fake supports only StringEncoder")
	}
	p.topics[msg.Topic] = append(p.topics[msg.Topic], string(value))
	return 0, 0, nil
}

// Values returns the values sent to the topic.
func (p *Producer) Values(topic string) []string {
	return p.topics[topic]
}
