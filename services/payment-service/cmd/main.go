package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"time"

	natsio "github.com/nats-io/nats.go"
	"github.com/rluders/obs-tutorial/services/payment-service/internal/config"

	"github.com/rluders/obs-tutorial/pkg/nats"
)

type OrderCreatedEvent struct {
	OrderID       string  `json:"order_id"`
	CustomerEmail string  `json:"customer_email"`
	Amount        float64 `json:"amount"`
	CreatedAt     string  `json:"created_at"`
}

type PaymentCompletedEvent struct {
	PaymentID     string  `json:"payment_id"`
	OrderID       string  `json:"order_id"`
	CustomerEmail string  `json:"customer_email"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	ProcessedAt   string  `json:"processed_at"`
}

func main() {
	cfg, err := config.LoadConfig("PAYMENT")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	rand.Seed(time.Now().UnixNano())

	nc := nats.MustConnect(cfg.NATS.URL)
	defer nc.Close()

	log.Printf("%s connected to NATS %s", cfg.ServiceName, cfg.NATS.URL)

	_, err = nc.Subscribe("order.created", func(msg *natsio.Msg) {
		var order OrderCreatedEvent
		if err := json.Unmarshal(msg.Data, &order); err != nil {
			log.Println("failed to unmarshal order.created:", err)
			return
		}

		time.Sleep(time.Duration(rand.Intn(500)+100) * time.Millisecond)

		payment := PaymentCompletedEvent{
			PaymentID:     randomPaymentID(),
			OrderID:       order.OrderID,
			CustomerEmail: order.CustomerEmail,
			Amount:        order.Amount,
			Status:        "success",
			ProcessedAt:   time.Now().UTC().Format(time.RFC3339Nano),
		}

		payload, err := json.Marshal(payment)
		if err != nil {
			log.Println("failed to marshal payment.completed:", err)
			return
		}

		if err := nc.Publish("payment.completed", payload); err != nil {
			log.Println("failed to publish payment.completed:", err)
			return
		}

		log.Println("processed payment for order", order.OrderID)
	})
	if err != nil {
		log.Fatal("failed to subscribe to order.created:", err)
	}

	select {}
}

func randomPaymentID() string {
	return "pay_" + time.Now().Format("150405")
}
