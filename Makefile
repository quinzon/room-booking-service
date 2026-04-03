up:
	docker compose up -d

down:
	docker compose down

lint:
	cd room-booking-service && golangci-lint run --fix

swagger:
	docker run --rm -p 8081:8080 -e SWAGGER_JSON=/app/api.yaml -v "$(CURDIR)/api.yaml:/app/api.yaml" swaggerapi/swagger-ui
