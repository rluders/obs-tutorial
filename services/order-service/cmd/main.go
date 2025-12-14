package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rluders/obs-tutorial/pkg/nats"
	"github.com/rluders/obs-tutorial/services/order-service/internal/config"
)

type CreateOrderRequest struct {
	CustomerEmail string  `json:"customer_email"`
	Amount        float64 `json:"amount"`
}

type OrderCreatedEvent struct {
	OrderID       string  `json:"order_id"`
	CustomerEmail string  `json:"customer_email"`
	Amount        float64 `json:"amount"`
	CreatedAt     string  `json:"created_at"`
}

func main() {
	// 1. Load configuration
	cfg, err := config.LoadConfig("ORDER")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Init randomness (yes, still ugly on purpose)
	rand.Seed(time.Now().UnixNano())

	// 3. Connect to NATS
	nc := nats.MustConnect(cfg.NATS.URL)
	defer nc.Close()

	// 4. Setup HTTP router
	r := chi.NewRouter()

	r.Post("/orders", func(w http.ResponseWriter, r *http.Request) {
		var req CreateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		orderID := fmt.Sprintf("ord_%d", rand.Intn(1_000_000))

		event := OrderCreatedEvent{
			OrderID:       orderID,
			CustomerEmail: req.CustomerEmail,
			Amount:        req.Amount,
			CreatedAt:     time.Now().UTC().Format(time.RFC3339Nano),
		}

		payload, err := json.Marshal(event)
		if err != nil {
			http.Error(w, "failed to marshal event", http.StatusInternalServerError)
			return
		}

		if err := nc.Publish("order.created", payload); err != nil {
			log.Println("failed to publish order.created:", err)
			http.Error(w, "failed to publish event", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(orderID))
	})

	// 5. Start HTTP server
	log.Printf(
		"%s listening on %s",
		cfg.ServiceName,
		cfg.HTTP.Addr,
	)

	if err := http.ListenAndServe(cfg.HTTP.Addr, r); err != nil {
		log.Fatal(err)
	}
}
