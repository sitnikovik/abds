package superset

// Dataset is one dataset of the Superset server.
type Dataset struct {
	// schema is the name of the ClickHouse database the dataset reads from.
	schema string

	// table is the name of the ClickHouse table the dataset reads from.
	table string
}

// NewDataset creates a Dataset that reads from the table of the schema.
func NewDataset(schema string, table string) Dataset {
	return Dataset{
		schema: schema,
		table:  table,
	}
}

// Schema returns the name of the ClickHouse database the dataset reads from.
func (d Dataset) Schema() string {
	return d.schema
}

// Table returns the name of the ClickHouse table the dataset reads from.
func (d Dataset) Table() string {
	return d.table
}
