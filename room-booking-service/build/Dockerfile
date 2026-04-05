FROM golang:1.26 AS base-stage

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .

FROM base-stage AS test-stage
RUN go test ./...

FROM test-stage AS build-stage
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o room-booking-service ./cmd/main/

FROM alpine:3.23.3 AS release-stage

WORKDIR /room-booking-service

RUN addgroup -S app && adduser -S -G app app

COPY --from=build-stage /build/room-booking-service .

USER app

CMD ["./room-booking-service"]
