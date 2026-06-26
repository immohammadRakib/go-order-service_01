package payment

import (
	"fmt"
	"time"
	"go-order-service_01/types" // 💡 নতুন নিউট্রাল টাইপ প্যাকেজ ইমপোর্ট
)

func ProcessPayment(ord types.OrderPayload) bool {
	fmt.Printf("\n💳 [Payment] Processing payment for Order: %s (Amount: ৳%.2f)...\n", ord.OrderID, ord.Amount)
	time.Sleep(2 * time.Second) 
	fmt.Printf("✅ [Payment] Payment SUCCESSFUL for Order: %s\n", ord.OrderID)
	return true
}
