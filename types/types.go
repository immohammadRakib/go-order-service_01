package types

import "time"

// অর্ডার ডেটা স্ট্রাকচার (কমন প্যাকেজে নিয়ে আসা হলো)
type OrderPayload struct {
	OrderID    string  `json:"orderId"`
	CustomerID string  `json:"customerId"`
	ProductID  string  `json:"productId"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"`
	Email      string  `json:"email"` 
}

// ইনভয়েস ডেটা স্ট্রাকচার
type Invoice struct {
	InvoiceID string    `json:"invoiceId"`
	OrderID   string    `json:"orderId"`
	Amount    float64   `json:"amount"`
	IssuedAt  time.Time `json:"issuedAt"`
	Status    string    `json:"status"`
}

// types/types.go এর ভেতর যোগ করুন
type CreateOrderInput struct {
	ProductID  string  `json:"productId" binding:"required"`
	Amount     float64 `json:"amount" binding:"required"`
	CustomerID string  `json:"customerId" binding:"required"`
	Email      string  `json:"email" binding:"required"`
}

