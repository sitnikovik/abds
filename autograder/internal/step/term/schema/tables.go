package schema

// Column describes one column of the logs table of the term work.
type Column struct {
	// Name is the name of the column.
	Name string
	// Typ is the ClickHouse type of the column.
	Typ string
}

// Logs are the columns of the logs table in the order the spec of the term work fixes them.
var Logs = []Column{
	{Name: "id", Typ: "UInt64"},
	{Name: "created_at", Typ: "DateTime"},
	{Name: "received_at", Typ: "DateTime"},
	{Name: "level", Typ: "Enum8('debug' = 1, 'info' = 2, 'warn' = 3, 'error' = 4, 'fatal' = 5)"},
	{Name: "source", Typ: "String"},
	{Name: "host", Typ: "String"},
	{Name: "environment", Typ: "String"},
	{Name: "message", Typ: "String"},
	{Name: "format", Typ: "Enum8('json' = 1, 'syslog' = 2, 'clf' = 3)"},
	{Name: "user_id", Typ: "Nullable(UInt64)"},
	{Name: "duration_ms", Typ: "Nullable(UInt32)"},
	{Name: "http_status_code", Typ: "Nullable(UInt16)"},
	{Name: "error_type", Typ: "Nullable(String)"},
	{Name: "stack_trace", Typ: "Nullable(String)"},
}
