package schema

// distSuffix is the suffix of the names of the Distributed wrapper tables.
const distSuffix = "_dist"

// Column describes a column the student must create on every node of the cluster.
type Column struct {
	// Name is the name of the column.
	Name string
	// Typ is the ClickHouse type of the column.
	Typ string
}

// Table describes a local table the student must create on every node of the cluster.
type Table struct {
	// Name is the name of the table.
	Name string
	// Engine is the name of the table engine as reported by system.tables.
	Engine string
	// Partition is the partition key expression the full engine of the table must contain,
	// empty when the table has no partition requirement.
	Partition string
	// Columns are the columns the table must have.
	Columns []Column
}

// Tables lists the local tables of lab 3 with their engines and columns.
//
// The billing mart carries the month partition the lab runs hinge on:
// every run of the dag rebuilds the partition of its month only.
var Tables = []Table{
	{
		Name:      "mart_billing",
		Engine:    "ReplicatedMergeTree",
		Partition: "toYYYYMM(billing_month)",
		Columns: []Column{
			{Name: "billing_month", Typ: "Date"},
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "address", Typ: "String"},
			{Name: "charged", Typ: "UInt64"},
			{Name: "paid", Typ: "UInt64"},
			{Name: "debt", Typ: "Int64"},
		},
	},
	{
		Name:   "bad_payments",
		Engine: "ReplicatedMergeTree",
		Columns: []Column{
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "user_id", Typ: "UInt64"},
			{Name: "price", Typ: "UInt64"},
			{Name: "invoice_deadline", Typ: "Date"},
			{Name: "created_at", Typ: "DateTime"},
			{Name: "quarantined_at", Typ: "DateTime"},
		},
	},
}
