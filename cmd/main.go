package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mthpedrosa/financial-exchange-challenge-wk/config"
	orderRepository "github.com/mthpedrosa/financial-exchange-challenge-wk/internal/adapter/repository"
	service "github.com/mthpedrosa/financial-exchange-challenge-wk/internal/app"
	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/dto"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	// load config
	cfg := config.LoadConfig()

	// postgres connection
	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Erro ao conectar no Postgres: %v", err)
	}
	defer db.Close()

	// rabbitMQ
	rabbitConn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatalf("Erro ao conectar no RabbitMQ: %v", err)
	}
	defer rabbitConn.Close()

	rabbitChannel, err := rabbitConn.Channel()
	if err != nil {
		log.Fatalf("Erro ao abrir canal RabbitMQ: %v", err)
	}
	defer rabbitChannel.Close()

	queue, err := rabbitChannel.QueueDeclare(
		"orders",
		true,  // durável
		false, // auto-delete
		false, // exclusiva
		false, // no-wait
		nil,   // argumentos
	)
	if err != nil {
		log.Fatalf("Erro ao declarar fila: %v", err)
	}

	msgs, err := rabbitChannel.Consume(
		queue.Name, // queue
		"",         // consumer
		false,      // auto-ack
		false,      // exclusive
		false,      // no-local
		false,      // no-wait
		nil,        // args
	)
	if err != nil {
		log.Fatalf("Erro ao consumir fila: %v", err)
	}

	// start services
	orderRepo := orderRepository.NewPostgresOrderRepository(db)
	orderApp := service.NewOrderService(orderRepo)

	// channel for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	log.Println("Worker iniciado, aguardando mensagens...")

	// process messages
	go func() {
		for msg := range msgs {
			var dto dto.OrderDTO
			if err := json.Unmarshal(msg.Body, &dto); err != nil {
				log.Printf("Erro ao deserializar ordem: %v", err)
				continue
			}

			fmt.Println("Ordem recebida:", dto)
			// convert
			order, err := dto.ToEntity()
			if err != nil {
				log.Printf("Erro ao converter DTO para entity: %v", err)
				continue
			}

			// process the order
			if err := orderApp.ProcessOrder(context.Background(), order); err != nil {
				log.Printf("Erro ao processar ordem: %v", err)
			}

			msg.Ack(false)
		}
	}()

	<-quit
	log.Println("Worker finalizado")
}
