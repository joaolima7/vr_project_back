package messaging

import (
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"vr_project_back/config"
	"vr_project_back/internal/domain/entity"
	"vr_project_back/internal/domain/repositories/notification"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	channel    *amqp.Channel
	config     *config.Config
	repository notification.NotificationRepository
	publisher  *Publisher
}

func NewConsumer(
	channel *amqp.Channel,
	cfg *config.Config,
	repo notification.NotificationRepository,
	publisher *Publisher,
) *Consumer {
	return &Consumer{
		channel:    channel,
		config:     cfg,
		repository: repo,
		publisher:  publisher,
	}
}

func (c *Consumer) Start() error {
	msgs, err := c.channel.Consume(
		c.config.GetEntryQueue(),
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			c.processMessage(msg)
		}
	}()

	log.Printf("Consumer iniciado %s", c.config.GetEntryQueue())
	return nil
}

func (c *Consumer) processMessage(msg amqp.Delivery) {
	var message EntryMessage
	if err := json.Unmarshal(msg.Body, &message); err != nil {
		log.Printf("Erro na desserializacao da mensagem: %v", err)
		msg.Nack(false, false)
		return
	}

	log.Printf("Processing message: %s", message.MessageID)

	processingTime := time.Duration(1+rand.Intn(2)) * time.Second
	time.Sleep(processingTime)

	status := entity.StatusProcessedSuccess
	if rand.Intn(10) == 0 {
		status = entity.StatusProcessingFailure
	}

	if err := c.repository.UpdateStatus(message.MessageID, status); err != nil {
		log.Printf("Erro ao atualizar o status: %v", err)
	}

	if err := c.publisher.PublishStatus(message.MessageID, string(status)); err != nil {
		log.Printf("Erro ao publicar status: %v", err)
	}

	log.Printf("Mensagem %s processada com status: %s", message.MessageID, status)
	msg.Ack(false)
}
