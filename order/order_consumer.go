package order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go-order-service_01/config"   
	"go-order-service_01/db"      
	"go-order-service_01/email"   
	"go-order-service_01/invoice" 
	"go-order-service_01/payment" 
	"go-order-service_01/types"   
)

func ListenToKafkaOrders() {
	// ১. কাফকা রিডার সেটআপ
	reader := config.NewKafkaReader("order_created", "go-order-group")
	defer reader.Close()

	fmt.Println(" [*] Go Microservice is waiting for Kafka signals on topic: 'order_created'...")

	for {
		// ২. কাফকা থেকে মেসেজ রিড করা
		m, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("❌ Error reading message from Kafka: %v", err)
			continue
		}

		fmt.Printf("\n📦 [Kafka] Received order signal")
		
		var ord types.OrderPayload
		if err := json.Unmarshal(m.Value, &ord); err != nil {
			log.Printf("❌ Error parsing order payload: %v", err)
			continue
		}

		// ৩. গো ডাটাবেজে (Direct Postgres) অর্ডার সেভ করা
		query := `INSERT INTO orders (product_id, customer_id, amount, email, status) VALUES ($1, $2, $3, $4, $5)`
		
		_, dbErr := db.Conn.Exec(context.Background(), query, 
			ord.ProductID, ord.CustomerID, ord.Amount, ord.Email, "PAID")

		if dbErr != nil {
			log.Printf("❌ Failed to save order in DB: %v", dbErr)
		} else {
			fmt.Printf(" ✅ Order for %s saved in Go PostgreSQL DB!\n", ord.Email)
		}

		// ৪. পাইপলাইন: পেমেন্ট -> PDF -> Email
		if success := payment.ProcessPayment(ord); success {
			// PDF জেনারেট করা
			pdfPath := invoice.GenerateInvoicePDF(ord)
			
			// ইমেইল পাঠানো
			if pdfPath != "" {
				email.SendInvoiceEmail(ord.Email, pdfPath)
			}
		}
	}
}
