package messaging

import (
	"fmt"
	"log"

	"vr_project_back/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConnection struct {
	conn    *amqp.Connection
	Channel *amqp.Channel
	config  *config.Config
}

func NewRabbitMQConnection(cfg *config.Config) (*RabbitMQConnection, error) {
	dsn := cfg.GetRabbitMQDSN()

	conn, err := amqp.Dial(dsn)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar no RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("falha ao abrir o channel: %w", err)
	}

	entryQueue := cfg.GetEntryQueue()
	statusQueue := cfg.GetStatusQueue()

	if err := declareQueue(channel, entryQueue); err != nil {
		channel.Close()
		conn.Close()
		return nil, err
	}

	if err := declareQueue(channel, statusQueue); err != nil {
		channel.Close()
		conn.Close()
		return nil, err
	}

	log.Printf("Conectado ao RabbitMQ - %s, %s", entryQueue, statusQueue)

	return &RabbitMQConnection{
		conn:    conn,
		Channel: channel,
		config:  cfg,
	}, nil
}

func declareQueue(ch *amqp.Channel, name string) error {
	_, err := ch.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}

func (r *RabbitMQConnection) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}
