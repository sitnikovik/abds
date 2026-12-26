// Package clickhouse provides a fake ClickHouse client for tests of the steps.
//
// Each rule matches a query by a substring, and the first matching rule answers the query.
// A query without a matching rule fails with an error.
//
// The arg rules match a query by a substring and by the formatted arguments of the call,
// so the same query text asked with different arguments can answer differently.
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

// countArgRule answers queries containing substr asked with args with n.
type countArgRule struct {
	// substr is the text the query must contain.
	substr string
	// args are the formatted arguments the call must pass.
	args string
	// n is the count returned for the query.
	n uint64
}

// countArgSeqRule answers successive queries containing substr asked with args with the next count of the sequence.
type countArgSeqRule struct {
	// substr is the text the query must contain.
	substr string
	// args are the formatted arguments the call must pass.
	args string
	// counts are the values returned by the successive queries.
	counts []uint64
	// idx is the index of the count the next query takes.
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

// stringsRule answers queries containing substr with rows.
type stringsRule struct {
	// substr is the text the query must contain.
	substr string
	// rows are the rows returned for the query.
	rows [][]string
}

// stringsArgRule answers queries containing substr asked with args with rows.
type stringsArgRule struct {
	// substr is the text the query must contain.
	substr string
	// args are the formatted arguments the call must pass.
	args string
	// rows are the rows returned for the query.
	rows [][]string
}

// stringsArgSeqRule answers successive queries containing substr asked with args with the next response of the sequence.
type stringsArgSeqRule struct {
	// substr is the text the query must contain.
	substr string
	// args are the formatted arguments the call must pass.
	args string
	// responses are the rows returned by the successive queries.
	responses [][][]string
	// idx is the index of the response the next query takes.
	idx int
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

// Client is a fake ClickHouse client that answers queries by matching rules.
type Client struct {
	// err is returned for every query when it is not nil.
	err error
	// execErr is returned by Exec when it is not nil.
	execErr error
	// execs are the queries Exec has run.
	execs []string
	// counts are the rules for Count.
	counts []countRule
	// countArgs are the arg rules for Count.
	countArgs []countArgRule
	// countArgSequences are the rules for successive Count queries with the same arguments.
	countArgSequences []countArgSeqRule
	// countSequences are the rules for successive Count queries.
	countSequences []countSeqRule
	// rows are the rules for Strings.
	rows []stringsRule
	// rowArgs are the arg rules for Strings.
	rowArgs []stringsArgRule
	// rowArgSequences are the rules for successive Strings queries with the same arguments.
	rowArgSequences []stringsArgSeqRule
	// sequences are the rules for successive Strings queries.
	sequences []stringsSeqRule
}

// Option configures a fake Client.
type Option func(*Client)

// WithCount answers Count for queries containing substr with n.
func WithCount(substr string, n uint64) Option {
	return func(c *Client) {
		c.counts = append(c.counts, countRule{substr: substr, n: n})
	}
}

// WithCountArgs answers Count for queries containing substr asked with args with n.
//
// The args are the formatted arguments of the call, see FormatArgs.
func WithCountArgs(substr string, n uint64, args string) Option {
	return func(c *Client) {
		c.countArgs = append(c.countArgs, countArgRule{substr: substr, args: args, n: n})
	}
}

// WithCountArgsSequence answers successive Count queries containing substr asked with args with the counts.
//
// The first query takes the first count, the second query takes the second one, and so on.
// After the counts end the last one repeats.
//
// The args are the formatted arguments of the call, see FormatArgs.
func WithCountArgsSequence(substr string, args string, counts ...uint64) Option {
	return func(c *Client) {
		c.countArgSequences = append(c.countArgSequences, countArgSeqRule{substr: substr, args: args, counts: counts})
	}
}

// WithStrings answers Strings for queries containing substr with rows.
func WithStrings(substr string, rows [][]string) Option {
	return func(c *Client) {
		c.rows = append(c.rows, stringsRule{substr: substr, rows: rows})
	}
}

// WithStringsArgs answers Strings for queries containing substr asked with args with rows.
//
// The args are the formatted arguments of the call, see FormatArgs.
func WithStringsArgs(substr string, rows [][]string, args string) Option {
	return func(c *Client) {
		c.rowArgs = append(c.rowArgs, stringsArgRule{substr: substr, args: args, rows: rows})
	}
}

// WithStringsArgsSequence answers successive Strings queries containing substr asked with args with the responses.
//
// The first query takes the first response, the second query takes the second one, and so on.
// After the responses end the last one repeats.
//
// The args are the formatted arguments of the call, see FormatArgs.
func WithStringsArgsSequence(substr string, args string, responses ...[][]string) Option {
	return func(c *Client) {
		c.rowArgSequences = append(c.rowArgSequences, stringsArgSeqRule{
			substr:    substr,
			args:      args,
			responses: responses,
		})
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

// WithExecError makes every Exec fail with err.
func WithExecError(err error) Option {
	return func(c *Client) {
		c.execErr = err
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

// FormatArgs returns the args of a query call as one comma-separated string.
//
// The arg rules of the fake match the call by this string.
func FormatArgs(args []any) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, fmt.Sprintf("%v", arg))
	}
	return strings.Join(parts, ",")
}

// Count returns the count of the first Count rule matching query.
//
// The arg rules answer first, then the arg sequences, then the sequences, then the static rules.
func (c *Client) Count(_ context.Context, query string, args ...any) (uint64, error) {
	if c.err != nil {
		return 0, c.err
	}
	callArgs := FormatArgs(args)
	for _, r := range c.countArgs {
		if strings.Contains(query, r.substr) && callArgs == r.args {
			return r.n, nil
		}
	}
	for i := range c.countArgSequences {
		r := &c.countArgSequences[i]
		if strings.Contains(query, r.substr) && callArgs == r.args {
			if len(r.counts) == 0 {
				return 0, errors.New("count arg sequence rule " + r.substr + " has no counts")
			}
			if r.idx >= len(r.counts) {
				r.idx = len(r.counts) - 1
			}
			n := r.counts[r.idx]
			r.idx++
			return n, nil
		}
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
// The arg rules answer first, then the arg sequences, then the sequences, then the static rules.
func (c *Client) Strings(_ context.Context, query string, _ int, args ...any) ([][]string, error) {
	if c.err != nil {
		return nil, c.err
	}
	callArgs := FormatArgs(args)
	for _, r := range c.rowArgs {
		if strings.Contains(query, r.substr) && callArgs == r.args {
			return r.rows, nil
		}
	}
	for i := range c.rowArgSequences {
		r := &c.rowArgSequences[i]
		if strings.Contains(query, r.substr) && callArgs == r.args {
			if len(r.responses) == 0 {
				return nil, errors.New("arg sequence rule " + r.substr + " has no responses")
			}
			if r.idx >= len(r.responses) {
				r.idx = len(r.responses) - 1
			}
			rows := r.responses[r.idx]
			r.idx++
			return rows, nil
		}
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
	return nil, fmt.Errorf("no strings rule matches query %q", query)
}

// Exec records the query and returns the error of the fake.
//
// The WithError error wins over the WithExecError one.
func (c *Client) Exec(_ context.Context, query string, _ ...any) error {
	if c.err != nil {
		return c.err
	}
	if c.execErr != nil {
		return c.execErr
	}
	c.execs = append(c.execs, query)
	return nil
}

// Execs returns the queries Exec has run.
func (c *Client) Execs() []string {
	return append([]string(nil), c.execs...)
}
