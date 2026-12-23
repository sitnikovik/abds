// Package billingschema provides the system table rows of a cluster with the lab 3 tables.
package billingschema

// hosts lists the nodes of the cluster the fixture rows cover.
var hosts = []string{
	"energosbyt_ch1",
	"energosbyt_ch2",
	"energosbyt_ch3",
	"energosbyt_ch4",
	"energosbyt_ch5",
	"energosbyt_ch6",
}

// Engines returns the system.tables rows of the lab 3 tables on every replica of the cluster.
//
// Every row holds the host name, the table name, the engine and the full engine of the table.
func Engines() [][]string {
	rows := make([][]string, 0, len(hosts)*4)
	for _, host := range hosts {
		rows = append(
			rows,
			[]string{
				host,
				"mart_billing",
				"ReplicatedMergeTree",
				"ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/mart_billing', '{replica}') PARTITION BY toYYYYMM(billing_month) ORDER BY (billing_month, realty_id)",
			},
			[]string{
				host,
				"mart_billing_dist",
				"Distributed",
				"DISTRIBUTED ENGINE = Distributed('energosbyt', 'energosbyt', 'mart_billing', (realty_id - 1) % 3)",
			},
			[]string{
				host,
				"bad_payments",
				"ReplicatedMergeTree",
				"ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/bad_payments', '{replica}') ORDER BY (realty_id, created_at)",
			},
			[]string{
				host,
				"bad_payments_dist",
				"Distributed",
				"DISTRIBUTED ENGINE = Distributed('energosbyt', 'energosbyt', 'bad_payments', (realty_id - 1) % 3)",
			},
		)
	}
	return rows
}

// Columns returns the system.columns rows of the lab 3 tables on every replica of the cluster.
//
// Every row holds the host name, the table name, the column name and the column type.
func Columns() [][]string {
	rows := make([][]string, 0, len(hosts)*12)
	for _, host := range hosts {
		for _, col := range [][]string{
			{"billing_month", "Date"},
			{"realty_id", "UInt64"},
			{"address", "String"},
			{"charged", "UInt64"},
			{"paid", "UInt64"},
			{"debt", "Int64"},
		} {
			rows = append(
				rows,
				[]string{host, "mart_billing", col[0], col[1]},
			)
		}
		for _, col := range [][]string{
			{"realty_id", "UInt64"},
			{"user_id", "UInt64"},
			{"price", "UInt64"},
			{"invoice_deadline", "Date"},
			{"created_at", "DateTime"},
			{"quarantined_at", "DateTime"},
		} {
			rows = append(
				rows,
				[]string{host, "bad_payments", col[0], col[1]},
			)
		}
	}
	return rows
}
