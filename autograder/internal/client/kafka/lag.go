package kafka

import (
	"fmt"

	sarama "github.com/IBM/sarama"
)

// saramaLag reads the offsets through the sarama client and the sarama cluster admin.
type saramaLag struct {
	// client reads the ends of the partitions.
	client sarama.Client
	// admin reads the offsets the consumer groups commit.
	admin sarama.ClusterAdmin
}

// Partitions returns the ids of the partitions of the topic.
func (s saramaLag) Partitions(topic string) ([]int32, error) {
	details, err := s.admin.DescribeTopics([]string{topic})
	if err != nil {
		return nil, fmt.Errorf("describe the topic %s: %w", topic, err)
	}
	if len(details) == 0 {
		return nil, fmt.Errorf("no description of the topic %s", topic)
	}
	if details[0].Err != sarama.ErrNoError {
		return nil, fmt.Errorf("describe the topic %s: %w", topic, details[0].Err)
	}
	partitions := make([]int32, 0, len(details[0].Partitions))
	for _, p := range details[0].Partitions {
		partitions = append(partitions, p.ID)
	}
	return partitions, nil
}

// Committed returns the offset the group reads next from for every partition of the topic.
//
// The offset is negative when the group has no commit for the partition.
func (s saramaLag) Committed(
	group string,
	topic string,
	partitions []int32,
) (map[int32]int64, error) {
	offsets, err := s.admin.ListConsumerGroupOffsets(group, map[string][]int32{topic: partitions})
	if err != nil {
		return nil, fmt.Errorf("list the offsets of the group %s: %w", group, err)
	}
	out := make(map[int32]int64, len(partitions))
	for _, p := range partitions {
		block := offsets.GetBlock(topic, p)
		if block == nil {
			return nil, fmt.Errorf("no offset of the group %s for the partition %d of the topic %s", group, p, topic)
		}
		out[p] = block.Offset
	}
	return out, nil
}

// End returns the offset of the next message the partition receives.
func (s saramaLag) End(topic string, partition int32) (int64, error) {
	offset, err := s.client.GetOffset(topic, partition, sarama.OffsetNewest)
	if err != nil {
		return 0, fmt.Errorf("read the end of the partition %d of the topic %s: %w", partition, topic, err)
	}
	return offset, nil
}

// Lag returns the sum of the lags of the group across the partitions of the topic.
//
// The lag of a partition is the number of the messages the group has not consumed yet.
// It returns an error if the partitions or the offsets of the group cannot be read.
func (c Client) Lag(topic string, group string) (uint64, error) {
	partitions, err := c.lag.Partitions(topic)
	if err != nil {
		return 0, err
	}
	committed, err := c.lag.Committed(group, topic, partitions)
	if err != nil {
		return 0, err
	}
	var total uint64
	for _, p := range partitions {
		end, err := c.lag.End(topic, p)
		if err != nil {
			return 0, err
		}
		next := committed[p]
		if next < 0 {
			next = 0
		}
		if end < next {
			return 0, fmt.Errorf(
				"the end %d of the partition %d of the topic %s is behind the committed offset %d",
				end,
				p,
				topic,
				next,
			)
		}
		total += uint64(end - next)
	}
	return total, nil
}

