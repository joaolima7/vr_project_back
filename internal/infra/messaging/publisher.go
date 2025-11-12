package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"vr_project_back/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	channel *amqp.Channel
	config  *config.Config
}

type EntryMessage struct {
	MessageID      string `json:"mensagemId"`
	MessageContent string `json:"conteudoMensagem"`
}

type StatusMessage struct {
	MessageID string `json:"mensagemId"`
	Status    string `json:"status"`
}

func NewPublisher(channel *amqp.Channel, cfg *config.Config) *Publisher {
	return &Publisher{
		channel: channel,
		config:  cfg,
	}
}

func (p *Publisher) PublishToEntryQueue(messageID, content string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	message := EntryMessage{
		MessageID:      messageID,
		MessageContent: content,
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("erro na serializacao da mensagem: %w", err)
	}

	err = p.channel.PublishWithContext(
		ctx,
		"",
		p.config.GetEntryQueue(),
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
		},
	)

	if err != nil {
		return fmt.Errorf("erro ao publicar mensagem: %w", err)
	}

	return nil
}

func (p *Publisher) PublishStatus(messageID string, status string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	message := StatusMessage{
		MessageID: messageID,
		Status:    status,
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("error na serializacao do status: %w", err)
	}

	err = p.channel.PublishWithContext(
		ctx,
		"",
		p.config.GetStatusQueue(),
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
		},
	)

	return err
}
