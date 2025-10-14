FROM golang:1.24.8 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o worker ./cmd/main.go

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/worker .

CMD ["./worker"]