package sharding

// Tables the routing rule check reads on every shard.
const (
	// realtyTable is the name of the table with the realties of the company.
	realtyTable = "dim_realty"
	// invoiceTable is the name of the table with the invoices.
	invoiceTable = "fact_invoice"
)
