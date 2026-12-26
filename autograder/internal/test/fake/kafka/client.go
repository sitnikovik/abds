// Package kafka provides a fake Kafka client for tests of the steps.
package kafka

import (
	"fmt"
)

// lagSeqRule answers successive Lag calls with the next lag of the sequence.
type lagSeqRule struct {
	// topic is the topic the rule answers for.
	topic string
	// group is the consumer group the rule answers for.
	group string
	// lags are the values returned by the successive Lag calls.
	lags []uint64
	// idx is the index of the lag the next call takes.
	idx int
}

// Client is a fake Kafka client that records the sent messages and answers the lag requests.
type Client struct {
	// err is returned by every call when it is not nil.
	err error
	// topics holds the sent values by their topics.
	topics map[string][]string
	// lagSeqs are the rules for successive Lag calls.
	lagSeqs []lagSeqRule
}

// Option configures a fake Client.
type Option func(*Client)

// WithLagSequence answers successive Lag calls for the group on the topic with the lags.
//
// The first call takes the first lag, the second call takes the second one, and so on.
// After the lags end the last one repeats.
func WithLagSequence(topic string, group string, lags ...uint64) Option {
	return func(c *Client) {
		c.lagSeqs = append(
			c.lagSeqs,
			lagSeqRule{
				topic: topic,
				group: group,
				lags:  lags,
			},
		)
	}
}

// NewClient creates a Client that returns err from every send, the options add the lag rules.
func NewClient(err error, opts ...Option) *Client {
	c := &Client{
		err:    err,
		topics: make(map[string][]string),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Send records the value of the topic and returns the error the fake was created with.
func (c *Client) Send(topic string, value string) error {
	if c.err != nil {
		return c.err
	}
	c.topics[topic] = append(c.topics[topic], value)
	return nil
}

// Lag returns the next lag of the first rule for the group on the topic.
//
// It returns an error if the fake has no rule for the group on the topic.
func (c *Client) Lag(topic string, group string) (uint64, error) {
	if c.err != nil {
		return 0, c.err
	}
	for i := range c.lagSeqs {
		r := &c.lagSeqs[i]
		if r.topic == topic && r.group == group {
			if len(r.lags) == 0 {
				return 0, fmt.Errorf("the lag rule for %s/%s has no lags", topic, group)
			}
			if r.idx >= len(r.lags) {
				r.idx = len(r.lags) - 1
			}
			lag := r.lags[r.idx]
			r.idx++
			return lag, nil
		}
	}
	return 0, fmt.Errorf("no lag rule for %s/%s", topic, group)
}

// Values returns the values sent to the topic.
func (c *Client) Values(topic string) []string {
	return c.topics[topic]
}
