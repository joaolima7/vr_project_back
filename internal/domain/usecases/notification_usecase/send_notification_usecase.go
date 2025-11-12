package notification_usecase

import (
	"vr_project_back/internal/domain/entity"
	"vr_project_back/internal/domain/repositories/notification"
)

type SendNotificationInputDTO struct {
	MessageContent string `json:"conteudoMensagem" validate:"required,min=1"`
}

type SendNotificationOutputDTO struct {
	MessageID string `json:"mensagemId"`
	Status    string `json:"status"`
}

type SendNotificationUseCase struct {
	Repository notification.NotificationRepository
	Publisher  MessagePublisher
}

type MessagePublisher interface {
	PublishToEntryQueue(messageID, content string) error
}

func NewSendNotificationUseCase(
	repo notification.NotificationRepository,
	publisher MessagePublisher,
) *SendNotificationUseCase {
	return &SendNotificationUseCase{
		Repository: repo,
		Publisher:  publisher,
	}
}

func (uc *SendNotificationUseCase) Execute(input SendNotificationInputDTO) (*SendNotificationOutputDTO, error) {

	notif := entity.NewNotification(input.MessageContent)

	if err := uc.Repository.Save(notif); err != nil {
		return nil, err
	}

	if err := uc.Publisher.PublishToEntryQueue(notif.MessageID, notif.MessageContent); err != nil {
		return nil, err
	}

	return &SendNotificationOutputDTO{
		MessageID: notif.MessageID,
		Status:    string(notif.Status),
	}, nil
}
