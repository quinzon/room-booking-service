SERVICE_DIR := room-booking-service

.PHONY: up down test lint check mocks e2e swagger

up:
	docker compose up -d

down:
	docker compose down

test:
	cd $(SERVICE_DIR) && go test ./...

lint:
	cd $(SERVICE_DIR) && golangci-lint run

check:
	$(MAKE) test
	$(MAKE) lint

mocks:
	cd $(SERVICE_DIR) && mockery --config .mockery.yaml

e2e:
	cd $(SERVICE_DIR) && go test -count=1 -tags=e2e ./test/e2e/...

swagger:
	docker run --rm -p 8081:8080 -e SWAGGER_JSON=/app/api.yaml -v "$(CURDIR)/api.yaml:/app/api.yaml" swaggerapi/swagger-ui
