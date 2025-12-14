.PHONY: up down logs order payment notification

up:
	docker-compose up --build -d

down:
	docker-compose down

logs:
	docker-compose logs -f

order:
	go run ./services/order-service/cmd/main.go

payment:
	go run ./services/payment-service/cmd/main.go

notification:
	go run ./services/notification-service/cmd/main.go
