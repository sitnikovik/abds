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
	// Columns are the columns the table must have.
	Columns []Column
}

// Tables lists the local tables of lab 2 with their engines and columns.
//
// The columns repeat the schema of lab 1 and add the new payments table.
var Tables = []Table{
	{
		Name:   "dim_realty",
		Engine: "ReplicatedMergeTree",
		Columns: []Column{
			{Name: "id", Typ: "UInt64"},
			{Name: "address", Typ: "String"},
			{Name: "square", Typ: "UInt32"},
			{Name: "type", Typ: "String"},
			{Name: "number", Typ: "String"},
			{Name: "rooms", Typ: "UInt8"},
			{Name: "floor", Typ: "UInt8"},
			{Name: "porch", Typ: "UInt8"},
			{Name: "created_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "dim_gauges",
		Engine: "ReplicatedMergeTree",
		Columns: []Column{
			{Name: "id", Typ: "UInt64"},
			{Name: "name", Typ: "String"},
			{Name: "country", Typ: "String"},
			{Name: "created_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "dim_tariffs",
		Engine: "ReplicatedReplacingMergeTree",
		Columns: []Column{
			{Name: "id", Typ: "UInt64"},
			{Name: "name", Typ: "String"},
			{Name: "price_day_kwph", Typ: "UInt32"},
			{Name: "price_night_kwph", Typ: "UInt32"},
			{Name: "valid_from", Typ: "DateTime"},
			{Name: "valid_to", Typ: "DateTime"},
			{Name: "created_at", Typ: "DateTime"},
			{Name: "updated_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "dim_users",
		Engine: "ReplicatedReplacingMergeTree",
		Columns: []Column{
			{Name: "id", Typ: "UInt64"},
			{Name: "fio", Typ: "String"},
			{Name: "phone", Typ: "String"},
			{Name: "phone_prev", Typ: "String"},
			{Name: "created_at", Typ: "DateTime"},
			{Name: "updated_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "fact_gauge_bindings",
		Engine: "ReplicatedVersionedCollapsingMergeTree",
		Columns: []Column{
			{Name: "gauge_id", Typ: "UInt64"},
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "created_at", Typ: "DateTime"},
			{Name: "sign", Typ: "Int8"},
			{Name: "version", Typ: "UInt64"},
		},
	},
	{
		Name:   "fact_meter_readings",
		Engine: "ReplicatedReplacingMergeTree",
		Columns: []Column{
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "user_id", Typ: "UInt64"},
			{Name: "tariff_id", Typ: "UInt64"},
			{Name: "gauge_id", Typ: "UInt64"},
			{Name: "reading_date", Typ: "Date"},
			{Name: "day_kw", Typ: "UInt32"},
			{Name: "night_kw", Typ: "UInt32"},
			{Name: "created_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "fact_invoice",
		Engine: "ReplicatedMergeTree",
		Columns: []Column{
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "user_id", Typ: "UInt64"},
			{Name: "tariff_id", Typ: "UInt64"},
			{Name: "gauge_id", Typ: "UInt64"},
			{Name: "day_kw", Typ: "UInt32"},
			{Name: "night_kw", Typ: "UInt32"},
			{Name: "price", Typ: "UInt64"},
			{Name: "deadline", Typ: "Date"},
			{Name: "created_at", Typ: "DateTime"},
		},
	},
	{
		Name:   "fact_payments",
		Engine: "ReplicatedMergeTree",
		Columns: []Column{
			{Name: "realty_id", Typ: "UInt64"},
			{Name: "user_id", Typ: "UInt64"},
			{Name: "price", Typ: "UInt64"},
			{Name: "invoice_deadline", Typ: "Date"},
			{Name: "created_at", Typ: "DateTime"},
		},
	},
}
