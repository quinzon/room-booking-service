up:
	docker compose up -d

down:
	docker compose down

lint:
	cd room-booking-service && golangci-lint run --fix
