package marts

// Column describes one column of a mart wrapper of the term work.
type Column struct {
	// Name is the name of the column.
	Name string
	// Typ is the ClickHouse type of the column.
	Typ string
}

// Mart describes one mart wrapper with the columns the spec of the term work fixes.
type Mart struct {
	// Name is the name of the Distributed wrapper over the mart.
	Name string
	// Columns are the columns of the wrapper in the order the spec lists them.
	Columns []Column
}

// Marts lists the three mart wrappers of the term work with their columns.
var Marts = []Mart{
	{
		Name: "mart_logs_by_time_dist",
		Columns: []Column{
			{Name: "hour", Typ: "DateTime"},
			{Name: "level", Typ: "Enum8('debug' = 1, 'info' = 2, 'warn' = 3, 'error' = 4, 'fatal' = 5)"},
			{Name: "log_count", Typ: "UInt64"},
		},
	},
	{
		Name: "mart_source_stats_dist",
		Columns: []Column{
			{Name: "hour", Typ: "DateTime"},
			{Name: "source", Typ: "String"},
			{Name: "log_count", Typ: "UInt64"},
			{Name: "error_count", Typ: "UInt64"},
			{Name: "last_seen", Typ: "DateTime"},
		},
	},
	{
		Name: "mart_error_types_dist",
		Columns: []Column{
			{Name: "hour", Typ: "DateTime"},
			{Name: "error_type", Typ: "String"},
			{Name: "source", Typ: "String"},
			{Name: "error_count", Typ: "UInt64"},
		},
	},
}
