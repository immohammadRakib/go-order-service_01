package db

import (
	"context"
	"fmt"
	"log"

	// 💡 Change this line to include /pgxpool
	"github.com/jackc/pgx/v5/pgxpool"
)

// Conn uses pgxpool.Pool
var Conn *pgxpool.Pool

func InitDB() {
	// your connection string
	connStr := "postgres://postgres:1234@localhost:5432/order_db"

	var err error
	// 💡 Use pgxpool instead of pgx
	Conn, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	err = Conn.Ping(context.Background())
	if err != nil {
		log.Fatalf("Database ping failed: %v\n", err)
	}

	fmt.Println("🐘 Successfully connected to PostgreSQL via Direct Driver (pgxpool)!")

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		product_id TEXT NOT NULL,
		customer_id TEXT NOT NULL,
		amount NUMERIC(10, 2) NOT NULL,
		email TEXT NOT NULL,
		status TEXT DEFAULT 'PENDING',
		created_at TIMESTAMP DEFAULT NOW()
	);`

	_, err = Conn.Exec(context.Background(), createTableQuery)
	if err != nil {
		log.Fatalf("Failed to create orders table: %v\n", err)
	}
}
