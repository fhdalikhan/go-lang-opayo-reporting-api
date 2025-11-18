package opayo

import "time"

type Config struct {
	Vendor    string
	User      string
	Password  string
	StartDate string // format: dd/mm/yyyy HH:MM:SS
	EndDate   string // format: dd/mm/yyyy HH:MM:SS
}

type Transaction struct {
	VendorTxCode string
	Started      time.Time
	Completed    time.Time
	VPSTxID      string
	BatchID      int
}

type Batch struct {
	BatchID           int
	AuthProcessorName string
	Completed         time.Time
	TransactionGroups []TransactionGroup
}

type TransactionGroup struct {
	Currency      string
	PaymentNumber int
}
