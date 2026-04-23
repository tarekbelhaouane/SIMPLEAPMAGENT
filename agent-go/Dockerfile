FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/agent ./cmd/agent

FROM alpine:3.20
WORKDIR /opt/agent
COPY --from=builder /out/agent ./agent

ENV KAFKA_BROKERS=kafka:9092
ENV KAFKA_TOPIC=monitoring.events
ENV COLLECTION_INTERVAL_SECONDS=5
ENV TARGET_PROCESS_PATTERN=java

ENTRYPOINT ["/opt/agent/agent"]

