package notification

import "vr_project_back/internal/domain/entity"

type NotificationRepository interface {
	Save(notification *entity.Notification) error
	FindByID(messageID string) (*entity.Notification, error)
	UpdateStatus(messageID string, status entity.NotificationStatus) error
}
