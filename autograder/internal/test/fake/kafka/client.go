// Package kafka provides a fake Kafka client for tests of the steps.
package kafka

// Client is a fake Kafka client that records the sent messages.
type Client struct {
	// err is returned by every send when it is not nil.
	err error
	// topics holds the sent values by their topics.
	topics map[string][]string
}

// NewClient creates a Client that returns err from every send.
func NewClient(err error) *Client {
	return &Client{
		err:    err,
		topics: make(map[string][]string),
	}
}

// Send records the value of the topic and returns the error the fake was created with.
func (c *Client) Send(topic string, value string) error {
	if c.err != nil {
		return c.err
	}
	c.topics[topic] = append(c.topics[topic], value)
	return nil
}

// Values returns the values sent to the topic.
func (c *Client) Values(topic string) []string {
	return c.topics[topic]
}
