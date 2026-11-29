package streaming

import (
	"context"
	"fmt"
	"time"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run sends control readings and payments to the topics of every shard and checks their arrival and the correction.
//
// It returns an error if a message cannot be sent, the stream does not deliver it in time,
// a control row lands on a wrong shard or the correction does not collapse.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	now := time.Now()
	createdAt := now.Format(dateLayout)
	correctedAt := now.Add(2 * time.Second).Format(dateLayout)
	for shard := 1; shard <= 3; shard++ {
		err := s.queue.Send(
			fmt.Sprintf("gauges_shard%d", shard),
			fmt.Sprintf(
				readingMessageFormat,
				controlRealtyBase+shard,
				controlDate,
				1000+shard,
				createdAt,
			),
		)
		if err != nil {
			return fmt.Errorf("send the control reading of shard %d: %w", shard, err)
		}
		err = s.queue.Send(
			fmt.Sprintf("payments_shard%d", shard),
			fmt.Sprintf(
				`{"realty_id":%d,"user_id":1,"price":%d,"invoice_deadline":"2026-11-10","created_at":"%s"}`,
				controlRealtyBase+shard,
				93000+shard,
				createdAt,
			),
		)
		if err != nil {
			return fmt.Errorf("send the control payment of shard %d: %w", shard, err)
		}
	}
	for shard := 1; shard <= 3; shard++ {
		err := s.WaitPlacement(
			ctx,
			uint64(controlRealtyBase+shard),
			createdAt,
			shard,
			readingsTable,
		)
		if err != nil {
			return fmt.Errorf("control reading of shard %d: %w", shard, err)
		}
	}
	for shard := 1; shard <= 3; shard++ {
		err := s.WaitPlacement(
			ctx,
			uint64(controlRealtyBase+shard),
			createdAt,
			shard,
			paymentsTable,
		)
		if err != nil {
			return fmt.Errorf("control payment of shard %d: %w", shard, err)
		}
	}
	err := s.queue.Send(
		"gauges_shard1",
		fmt.Sprintf(
			readingMessageFormat,
			controlRealtyBase+1,
			controlDate,
			9001,
			correctedAt,
		),
	)
	if err != nil {
		return fmt.Errorf("send the correction of shard 1: %w", err)
	}
	err = s.WaitCorrection(
		ctx,
		uint64(controlRealtyBase+1),
		controlDate,
		createdAt,
	)
	if err != nil {
		return fmt.Errorf("correction of the control reading: %w", err)
	}
	return nil
}

// WaitPlacement polls the cluster until the control row of realty with created lies on both replicas of shard.
//
// The replicas of shard N are the nodes ch(2N-1) and ch(2N), the node names are fixed by the lab spec.
// It returns the error of the last check when the stream does not deliver the row in time.
func (s Step) WaitPlacement(
	ctx context.Context,
	realty uint64,
	created string,
	shard int,
	table string,
) error {
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		counts := make([]uint64, 0, 2)
		var queryErr error
		for _, node := range []int{shard*2 - 1, shard * 2} {
			n, err := s.db.Count(
				ctx,
				fmt.Sprintf(
					"SELECT count() FROM remote('energosbyt_ch%d', %s.%s) WHERE realty_id = ? AND created_at = ?",
					node,
					s.database,
					table,
				),
				realty,
				created,
			)
			if err != nil {
				queryErr = fmt.Errorf("count the control row on node ch%d: %w", node, err)
				break
			}
			counts = append(counts, n)
		}
		if queryErr != nil {
			last = queryErr
		} else {
			last = expect.All(
				errs.Wrap(
					number.Equal(counts[0], 1),
					fmt.Sprintf("first replica of shard %d holds the control row, got %d", shard, counts[0]),
				),
				errs.Wrap(
					number.Equal(counts[1], 1),
					fmt.Sprintf("second replica of shard %d holds the control row, got %d", shard, counts[1]),
				),
			)
			if last == nil {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}

// WaitCorrection polls the cluster until the control reading of realty for date collapses on every replica.
//
// It returns the error of the last check when the stream does not deliver the correction in time.
func (s Step) WaitCorrection(
	ctx context.Context,
	realty uint64,
	date string,
	created string,
) error {
	rawQuery := fmt.Sprintf(
		"SELECT count() FROM clusterAllReplicas('energosbyt', %s.fact_meter_readings) WHERE realty_id = ? AND reading_date = ? AND created_at >= ?",
		s.database,
	)
	finalQuery := fmt.Sprintf(
		"SELECT count() FROM clusterAllReplicas('energosbyt', %s.fact_meter_readings) FINAL WHERE realty_id = ? AND reading_date = ? AND created_at >= ?",
		s.database,
	)
	var last error
	deadline := time.Now().Add(s.pollTimeout)
	for {
		raw, err := s.db.Count(
			ctx,
			rawQuery,
			realty,
			date,
			created,
		)
		if err != nil {
			last = fmt.Errorf("count the control rows: %w", err)
		} else {
			final, err := s.db.Count(
				ctx,
				finalQuery,
				realty,
				date,
				created,
			)
			if err != nil {
				last = fmt.Errorf("count the collapsed control rows: %w", err)
			} else {
				last = expect.All(
					errs.Wrap(
						number.Equal(raw, 4),
						"control rows the stream delivered",
					),
					errs.Wrap(
						number.Equal(final, 2),
						"control rows after the collapse",
					),
				)
				if last == nil {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(s.pollInterval)
	}
}
