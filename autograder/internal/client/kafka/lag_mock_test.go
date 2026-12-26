package kafka_test

import (
	"fmt"
)

// LagSource is a fake lag source with fixed partitions, commits and ends.
type LagSource struct {
	// partitionsErr is returned by Partitions when it is not nil.
	partitionsErr error
	// committedErr is returned by Committed when it is not nil.
	committedErr error
	// endErr is returned by End when it is not nil.
	endErr error
	// partitions are the ids of the partitions of every topic.
	partitions []int32
	// committed are the next offsets of the group by the partition id.
	committed map[int32]int64
	// ends are the ends of the partitions by the partition id.
	ends map[int32]int64
}

// LagOption configures a fake LagSource.
type LagOption func(*LagSource)

// WithLagPartitions makes Partitions return the ids of the partitions.
func WithLagPartitions(ids ...int32) LagOption {
	return func(l *LagSource) {
		l.partitions = ids
	}
}

// WithLagCommitted makes Committed return next as the offset the group reads next from the partition.
func WithLagCommitted(partition int32, next int64) LagOption {
	return func(l *LagSource) {
		l.committed[partition] = next
	}
}

// WithLagEnd makes End return end as the end of the partition.
func WithLagEnd(partition int32, end int64) LagOption {
	return func(l *LagSource) {
		l.ends[partition] = end
	}
}

// WithLagPartitionsError makes Partitions fail with err.
func WithLagPartitionsError(err error) LagOption {
	return func(l *LagSource) {
		l.partitionsErr = err
	}
}

// WithLagCommittedError makes Committed fail with err.
func WithLagCommittedError(err error) LagOption {
	return func(l *LagSource) {
		l.committedErr = err
	}
}

// WithLagEndError makes End fail with err.
func WithLagEndError(err error) LagOption {
	return func(l *LagSource) {
		l.endErr = err
	}
}

// NewLagSource creates a LagSource configured by opts.
func NewLagSource(opts ...LagOption) *LagSource {
	l := &LagSource{
		committed: make(map[int32]int64),
		ends:      make(map[int32]int64),
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Partitions returns the ids of the partitions the fake was configured with.
func (l *LagSource) Partitions(string) ([]int32, error) {
	if l.partitionsErr != nil {
		return nil, l.partitionsErr
	}
	return l.partitions, nil
}

// Committed returns the next offsets the fake was configured with.
func (l *LagSource) Committed(string, string, []int32) (map[int32]int64, error) {
	if l.committedErr != nil {
		return nil, l.committedErr
	}
	return l.committed, nil
}

// End returns the end of the partition the fake was configured with.
func (l *LagSource) End(_ string, partition int32) (int64, error) {
	if l.endErr != nil {
		return 0, l.endErr
	}
	end, ok := l.ends[partition]
	if !ok {
		return 0, fmt.Errorf("no end of the partition %d", partition)
	}
	return end, nil
}
