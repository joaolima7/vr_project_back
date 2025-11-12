package notification_usecase

import (
	"vr_project_back/internal/domain/repositories/notification"
)

type GetStatusOutputDTO struct {
	MessageID string `json:"mensagemId"`
	Status    string `json:"status"`
}

type GetStatusUseCase struct {
	Repository notification.NotificationRepository
}

func NewGetStatusUseCase(repo notification.NotificationRepository) *GetStatusUseCase {
	return &GetStatusUseCase{Repository: repo}
}

func (uc *GetStatusUseCase) Execute(messageID string) (*GetStatusOutputDTO, error) {
	notif, err := uc.Repository.FindByID(messageID)
	if err != nil {
		return &GetStatusOutputDTO{
			MessageID: messageID,
			Status:    string("AGUARDANDO_PROCESSAMENTO"),
		}, nil
	}

	return &GetStatusOutputDTO{
		MessageID: notif.MessageID,
		Status:    string(notif.Status),
	}, nil
}
