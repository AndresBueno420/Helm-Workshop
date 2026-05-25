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

func processOrder(order Order) {
	// Simula el procesamiento de la orden (ej: guardar en DB, notificar, etc.)
	log.Printf("Procesando orden #%d | Producto: %s | Cantidad: %d | Recibida: %s",
		order.ID, order.Product, order.Quantity, order.Timestamp)
	time.Sleep(1 * time.Second) // simula trabajo
	log.Printf("Orden #%d procesada correctamente", order.ID)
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

	// Limita a procesar 1 mensaje a la vez (fair dispatch)
	ch.Qos(1, 0, false)

	_, err = ch.QueueDeclare(
		"ordenes",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Error declarando cola: %v", err)
	}

	msgs, err := ch.Consume(
		"ordenes",
		"",    // consumer tag (vacío = generado por RabbitMQ)
		false, // auto-ack: false = confirmamos manualmente al terminar
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Error registrando consumer: %v", err)
	}

	log.Println("Consumer listo. Esperando órdenes...")

	for msg := range msgs {
		var order Order
		if err := json.Unmarshal(msg.Body, &order); err != nil {
			log.Printf("Error parseando mensaje: %v. Descartando.", err)
			msg.Nack(false, false) // rechaza sin reencolar
			continue
		}

		processOrder(order)
		msg.Ack(false) // confirma que el mensaje fue procesado exitosamente
	}
}
