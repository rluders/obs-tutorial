package main

import (
	"encoding/json"
	"fmt"
	"log"

	natsio "github.com/nats-io/nats.go"
	"github.com/rluders/obs-tutorial/pkg/nats"
	"github.com/rluders/obs-tutorial/services/notification-service/internal/config"
)

type PaymentCompletedEvent struct {
	PaymentID     string  `json:"payment_id"`
	OrderID       string  `json:"order_id"`
	CustomerEmail string  `json:"customer_email"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	ProcessedAt   string  `json:"processed_at"`
}

func main() {
	cfg, err := config.LoadConfig("NOTIFICATION")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	nc := nats.MustConnect(cfg.NATS.URL)
	defer nc.Close()

	log.Printf("%s connected to NATS %s", cfg.ServiceName, cfg.NATS.URL)

	_, err = nc.Subscribe("payment.completed", func(msg *natsio.Msg) {
		var payment PaymentCompletedEvent
		if err := json.Unmarshal(msg.Data, &payment); err != nil {
			log.Println("failed to unmarshal payment.completed:", err)
			return
		}

		if payment.Status != "success" {
			log.Println("ignoring payment with status:", payment.Status)
			return
		}

		fmt.Printf(
			"sending payment confirmation to %s for order %s (amount=%.2f)\n",
			payment.CustomerEmail,
			payment.OrderID,
			payment.Amount,
		)
	})
	if err != nil {
		log.Fatal("failed to subscribe to payment.completed:", err)
	}

	select {}
}
