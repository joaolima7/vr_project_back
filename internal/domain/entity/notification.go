package entity

import (
	"time"

	"github.com/google/uuid"
)

type NotificationStatus string

const (
	StatusPending           NotificationStatus = "AGUARDANDO_PROCESSAMENTO"
	StatusProcessedSuccess  NotificationStatus = "PROCESSADO_SUCESSO"
	StatusProcessingFailure NotificationStatus = "FALHA_PROCESSAMENTO"
	StatusQueued            NotificationStatus = "ENFILEIRADO"
)

type Notification struct {
	MessageID      string
	MessageContent string
	Status         NotificationStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewNotification(content string) *Notification {
	now := time.Now()
	return &Notification{
		MessageID:      uuid.New().String(),
		MessageContent: content,
		Status:         StatusQueued,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func (n *Notification) UpdateStatus(status NotificationStatus) {
	n.Status = status
	n.UpdatedAt = time.Now()
}
