package order

import (
	"context" // 💡 এখানে context মডিউলটি যুক্ত করা হয়েছে
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go-order-service_01/types"
	"github.com/segmentio/kafka-go" // 💡 কাফকা প্রডিউসার ইমপোর্ট
)

// ইন-মেমোরি ডাটাবেজ (টেবিল ফাঁকা থাকার সমাধান)
var OrderTable []types.OrderPayload

func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input types.CreateOrderInput
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// নতুন অর্ডার অবজেক্ট তৈরি (অর্ডার টেবিলে ইনসার্ট হওয়া)
	newOrder := types.OrderPayload{
		OrderID:    fmt.Sprintf("ORD-%d", time.Now().Unix()),
		CustomerID: input.CustomerID,
		ProductID:  input.ProductID,
		Amount:     input.Amount,
		Email:      input.Email, 
		Status:     "PENDING",
	}

	OrderTable = append(OrderTable, newOrder)
	fmt.Printf("\n📝 [DB] New Order saved in Go DB! OrderID: %s\n", newOrder.OrderID)

	// 💡 কাফকাতে মেসেজ পাঠানো (যাতে পেমেন্ট ও ইনভয়েস লিসেন করতে পারে)
	go publishOrderToKafka(context.Background(), newOrder) // 💡 এখানে r.Context() পাস করা হয়েছে

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newOrder)
}

// কাfকা প্রডিউসার ফাংশন
func publishOrderToKafka(ctx context.Context, ord types.OrderPayload) {
	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    "order_created",
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	payload, _ := json.Marshal(ord)
	err := writer.WriteMessages(ctx, kafka.Message{
		Value: payload,
	})

	if err != nil {
		fmt.Printf("❌ Failed to publish to Kafka: %v\n", err)
	} else {
		fmt.Println("🚀 [Kafka] Order event published successfully!")
	}
}
