// Package clickhouse provides a fake ClickHouse client for tests of the steps.
//
// Each rule matches a query by a substring, and the first matching rule answers the query.
// A query without a matching rule fails with an error.
package clickhouse

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// countRule answers queries containing substr with n.
type countRule struct {
	// substr is the text the query must contain.
	substr string
	// n is the count returned for the query.
	n uint64
}

// stringsRule answers queries containing substr with rows.
type stringsRule struct {
	// substr is the text the query must contain.
	substr string
	// rows are the rows returned for the query.
	rows [][]string
}

// stringsSeqRule answers successive queries containing substr with the next response of the sequence.
type stringsSeqRule struct {
	// substr is the text the query must contain.
	substr string
	// responses are the rows returned by the successive queries.
	responses [][][]string
	// idx is the index of the response the next query takes.
	idx int
}

// countSeqRule answers successive queries containing substr with the next count of the sequence.
type countSeqRule struct {
	// substr is the text the query must contain.
	substr string
	// counts are the values returned by the successive queries.
	counts []uint64
	// idx is the index of the count the next query takes.
	idx int
}

// Client is a fake ClickHouse client that answers queries by matching rules.
type Client struct {
	// err is returned for every query when it is not nil.
	err error
	// counts are the rules for Count.
	counts []countRule
	// rows are the rules for Strings.
	rows []stringsRule
	// sequences are the rules for successive Strings queries.
	sequences []stringsSeqRule
	// countSequences are the rules for successive Count queries.
	countSequences []countSeqRule
}

// Option configures a fake Client.
type Option func(*Client)

// WithCount answers Count for queries containing substr with n.
func WithCount(substr string, n uint64) Option {
	return func(c *Client) {
		c.counts = append(c.counts, countRule{substr: substr, n: n})
	}
}

// WithStrings answers Strings for queries containing substr with rows.
func WithStrings(substr string, rows [][]string) Option {
	return func(c *Client) {
		c.rows = append(c.rows, stringsRule{substr: substr, rows: rows})
	}
}

// WithStringsSequence answers successive Strings queries containing substr with the responses.
//
// The first query takes the first response, the second query takes the second one, and so on.
// After the responses end the last one repeats.
func WithStringsSequence(substr string, responses ...[][]string) Option {
	return func(c *Client) {
		c.sequences = append(c.sequences, stringsSeqRule{substr: substr, responses: responses})
	}
}

// WithCountSequence answers successive Count queries containing substr with the counts.
//
// The first query takes the first count, the second query takes the second one, and so on.
// After the counts end the last one repeats.
func WithCountSequence(substr string, counts ...uint64) Option {
	return func(c *Client) {
		c.countSequences = append(c.countSequences, countSeqRule{substr: substr, counts: counts})
	}
}

// WithError makes every query fail with err.
func WithError(err error) Option {
	return func(c *Client) {
		c.err = err
	}
}

// NewClient creates a fake Client configured by opts.
func NewClient(opts ...Option) *Client {
	c := &Client{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Count returns the count of the first Count rule matching query.
//
// The sequence rules answer first, then the static rules.
func (c *Client) Count(_ context.Context, query string, _ ...any) (uint64, error) {
	if c.err != nil {
		return 0, c.err
	}
	for i := range c.countSequences {
		r := &c.countSequences[i]
		if strings.Contains(query, r.substr) {
			if len(r.counts) == 0 {
				return 0, errors.New("count sequence rule " + r.substr + " has no counts")
			}
			if r.idx >= len(r.counts) {
				r.idx = len(r.counts) - 1
			}
			n := r.counts[r.idx]
			r.idx++
			return n, nil
		}
	}
	for _, r := range c.counts {
		if strings.Contains(query, r.substr) {
			return r.n, nil
		}
	}
	return 0, fmt.Errorf("no count rule matches query %q", query)
}

// Strings returns the rows of the first rule matching query.
//
// The sequence rules answer first, then the static rules.
func (c *Client) Strings(_ context.Context, query string, _ int, _ ...any) ([][]string, error) {
	if c.err != nil {
		return nil, c.err
	}
	for i := range c.sequences {
		r := &c.sequences[i]
		if strings.Contains(query, r.substr) {
			if len(r.responses) == 0 {
				return nil, errors.New("sequence rule " + r.substr + " has no responses")
			}
			if r.idx >= len(r.responses) {
				r.idx = len(r.responses) - 1
			}
			rows := r.responses[r.idx]
			r.idx++
			return rows, nil
		}
	}
	for _, r := range c.rows {
		if strings.Contains(query, r.substr) {
			return r.rows, nil
		}
	}
	return nil, errors.New("no strings rule matches query " + query)
}
