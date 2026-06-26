package order

import "time"

// অর্ডার ডেটা স্ট্রাকচার
type OrderPayload struct {
	OrderID    string  `json:"orderId"`
	CustomerID string  `json:"customerId"`
	ProductID  string  `json:"productId"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"`
}

// ইনভয়েস ডেটা স্ট্রাকচার
type Invoice struct {
	InvoiceID string    `json:"invoiceId"`
	OrderID   string    `json:"orderId"`
	Amount    float64   `json:"amount"`
	IssuedAt  time.Time `json:"issuedAt"`
	Status    string    `json:"status"`
}
