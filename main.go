package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
       
	"github.com/joho/godotenv"
	"go-order-service_01/db"
	"go-order-service_01/order"
)

func main() {
	// Load environment variables from .env file
	_ = godotenv.Load()

	// ১. ডাটাবেজ কানেকশন শুরু
	db.InitDB()
	// অ্যাপ বন্ধ হওয়ার সময় ডাটাবেজ কানেকশন ক্লোজ করা
	if db.Conn != nil {
		defer db.Conn.Close()
	}

	// ২. ডাটাবেজ পিং (Ping) চেক করা ৫ সেকেন্ড টাইম-আউট সহ
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.Conn.Ping(ctx); err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}
	fmt.Println("✅ Database connection verified!")

	// ৩. ব্যাকগ্রাউন্ডে কাফকা লিসেনার চালু করা
	go order.ListenToKafkaOrders()

	// ৪. এপিআই রাউট সেটআপ
	http.HandleFunc("/orders", order.CreateOrderHandler)

	// ৫. হেলথ চেক এন্ডপয়েন্ট (ফিক্সড লাইন)
	http.HandleFunc("/order/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 💡 এখানে []byte ব্যবহার করা হয়েছে যাতে স্ট্রিংটা সঠিকভাবে বাইটে কনভার্ট হয়
		w.Write([]byte(`{"service": "Order Service", "status": "Healthy"}`))
	})

	fmt.Println("🚀 Go Order Service started on :3001")
	// সার্ভার স্টার্ট
	if err := http.ListenAndServe(":3001", nil); err != nil {
		log.Fatal(err)
	}
}
