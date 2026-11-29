package streaming

const (
	// controlRealtyBase is the base id of the control objects, the object of shard N has the id base + N.
	controlRealtyBase = 990000
	// controlDate is the reading date of the control readings.
	controlDate = "2026-10-01"
	// dateLayout is the layout of the created_at timestamps of the control messages.
	dateLayout = "2006-01-02 15:04:05"
	// readingsTable is the name of the table the control readings arrive at.
	readingsTable = "fact_meter_readings"
	// paymentsTable is the name of the table the control payments arrive at.
	paymentsTable = "fact_payments"
)

// readingMessageFormat is the format of the control reading message,
// it takes the realty id, the date, the day_kw and the created_at.
const readingMessageFormat = `
{"realty_id":%d,
"user_id":1,
"tariff_id":1,
"gauge_id":1,
"reading_date":"%s",
"day_kw":%d,
"night_kw":300,
"created_at":"%s"}`
