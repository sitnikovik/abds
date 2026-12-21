package quarantine

const (
	// orphanRealtyID is the id of the object of the orphan payment, it has no invoice and no object.
	orphanRealtyID = 999999
	// orphanUserID is the id of the owner of the orphan payment.
	orphanUserID = 1
	// orphanPrice is the price of the orphan payment in kopecks.
	orphanPrice = 77777
	// dateLayout is the layout of the created_at timestamps of the control messages.
	dateLayout = "2006-01-02 15:04:05"
)

// orphanMessageFormat is the format of the orphan payment message,
// it takes the invoice deadline and the created_at.
const orphanMessageFormat = `
{"realty_id":%d,
"user_id":%d,
"price":%d,
"invoice_deadline":"%s",
"created_at":"%s"}`

// invoiceMonth is the filter of the invoices of a billing month:
// a deadline on the 10th day of the next month belongs to the month before it.
const invoiceMonth = "toStartOfMonth(dateSub(deadline, INTERVAL 1 MONTH)) = ?"
