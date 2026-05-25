package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Order struct {
	ID        int    `json:"id"`
	Product   string `json:"product"`
	Quantity  int    `json:"quantity"`
	Timestamp string `json:"timestamp"`
}

func connectWithRetry(url string) (*amqp.Connection, error) {
	for i := 1; i <= 10; i++ {
		conn, err := amqp.Dial(url)
		if err == nil {
			log.Println("Conectado a RabbitMQ")
			return conn, nil
		}
		log.Printf("Intento %d/10 fallido: %v. Reintentando en 5s...", i, err)
		time.Sleep(5 * time.Second)
	}
	return nil, fmt.Errorf("no se pudo conectar a RabbitMQ después de 10 intentos")
}

func main() {
	host := os.Getenv("RABBITMQ_HOST")
	user := os.Getenv("RABBITMQ_USER")
	pass := os.Getenv("RABBITMQ_PASS")

	url := fmt.Sprintf("amqp://%s:%s@%s:5672/", user, pass, host)

	conn, err := connectWithRetry(url)
	if err != nil {
		log.Fatalf("Error fatal: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error abriendo canal: %v", err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(
		"ordenes", // nombre de la cola
		true,      // durable: sobrevive reinicios de RabbitMQ
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,
	)
	if err != nil {
		log.Fatalf("Error declarando cola: %v", err)
	}

	products := []string{"Laptop", "Monitor", "Teclado", "Mouse", "Auriculares"}

	for i := 1; ; i++ {
		order := Order{
			ID:        i,
			Product:   products[i%len(products)],
			Quantity:  (i % 5) + 1,
			Timestamp: time.Now().Format(time.RFC3339),
		}

		body, _ := json.Marshal(order)

		err = ch.Publish(
			"",        // exchange vacío = default exchange
			"ordenes", // routing key = nombre de la cola
			false,
			false,
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         body,
				DeliveryMode: amqp.Persistent, // el mensaje sobrevive reinicios
			},
		)
		if err != nil {
			log.Printf("Error publicando: %v", err)
		} else {
			log.Printf("Orden enviada: %s", string(body))
		}

		time.Sleep(3 * time.Second)
	}
}
