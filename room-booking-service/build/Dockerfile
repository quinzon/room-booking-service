FROM golang:1.26 AS build-stage

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .

FROM build-stage AS build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o room-booking-service ./cmd/main/

FROM alpine:latest AS release-stage

WORKDIR /room-booking-service

RUN addgroup -S app && adduser -S -G app app

COPY --from=build /build/room-booking-service .

USER app

CMD ["./room-booking-service"]
