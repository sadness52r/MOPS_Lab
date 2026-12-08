FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/iot_controller ./cmd/iot_controller
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/data_simulator ./cmd/data_simulator
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/rule_engine ./cmd/rule_engine

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/iot_controller /bin/iot_controller
COPY --from=builder /bin/data_simulator /bin/data_simulator
COPY --from=builder /bin/rule_engine /bin/rule_engine
