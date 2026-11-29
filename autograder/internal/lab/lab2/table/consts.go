// Package table holds the names of the ClickHouse tables of lab 2.
package table

// Names of the Distributed wrappers the steps of lab 2 read through.
const (
	// RealtyDistributed is the name of the wrapper over the realties of the company.
	RealtyDistributed = "dim_realty_dist"
	// GaugesDistributed is the name of the wrapper over the gauges.
	GaugesDistributed = "dim_gauges_dist"
	// UsersDistributed is the name of the wrapper over the owners.
	UsersDistributed = "dim_users_dist"
	// BindingsDistributed is the name of the wrapper over the gauge installations.
	BindingsDistributed = "fact_gauge_bindings_dist"
	// InvoicesDistributed is the name of the wrapper over the invoices.
	InvoicesDistributed = "fact_invoice_dist"
	// TariffDistributed is the name of the wrapper over the tariffs.
	TariffDistributed = "dim_tariffs_dist"
	// PaymentsDistributed is the name of the wrapper over the payments.
	PaymentsDistributed = "fact_payments_dist"
)
