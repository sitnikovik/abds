// Package clusterschema provides the rows a correct lab 2 cluster reports from the system tables.
package clusterschema

import (
	"github.com/sitnikovik/abds/autograder/internal/test/fixture/schema"
)

// Hosts returns the host names of the six nodes of a correct lab 2 cluster.
func Hosts() []string {
	return []string{
		"energosbyt_ch1",
		"energosbyt_ch2",
		"energosbyt_ch3",
		"energosbyt_ch4",
		"energosbyt_ch5",
		"energosbyt_ch6",
	}
}

// Engines returns the rows of system.tables for a correct lab 2 cluster:
// the Replicated local tables and the Distributed wrappers on every node.
func Engines() [][]string {
	rows := make([][]string, 0, len(Hosts())*(len(schema.Engines())+1)*2)
	for _, host := range Hosts() {
		for _, row := range schema.Engines() {
			rows = append(
				rows,
				[]string{host, row[0], "Replicated" + row[1]},
				[]string{host, row[0] + "_dist", "Distributed"},
			)
		}
		rows = append(
			rows,
			[]string{host, "fact_payments", "ReplicatedMergeTree"},
			[]string{host, "fact_payments_dist", "Distributed"},
		)
	}
	return rows
}

// Columns returns the rows of system.columns for a correct lab 2 cluster:
// the columns of the lab 1 tables and the new payments table on every node.
func Columns() [][]string {
	rows := make([][]string, 0, len(Hosts())*(len(schema.Columns())+5))
	for _, host := range Hosts() {
		for _, row := range schema.Columns() {
			rows = append(
				rows,
				[]string{host, row[0], row[1], row[2]},
			)
		}
		rows = append(
			rows,
			[]string{host, "fact_payments", "realty_id", "UInt64"},
			[]string{host, "fact_payments", "user_id", "UInt64"},
			[]string{host, "fact_payments", "price", "UInt64"},
			[]string{host, "fact_payments", "invoice_deadline", "Date"},
			[]string{host, "fact_payments", "created_at", "DateTime"},
		)
	}
	return rows
}
