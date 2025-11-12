package notification

import (
	"fmt"
	"sync"

	"vr_project_back/internal/domain/entity"
)

type NotificationRepositoryImpl struct {
	store map[string]*entity.Notification
	mu    sync.RWMutex
}

func NewNotificationRepositoryImpl() *NotificationRepositoryImpl {
	return &NotificationRepositoryImpl{
		store: make(map[string]*entity.Notification),
	}
}

func (r *NotificationRepositoryImpl) Save(notification *entity.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[notification.MessageID] = notification
	return nil
}

func (r *NotificationRepositoryImpl) FindByID(messageID string) (*entity.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	notif, exists := r.store[messageID]
	if !exists {
		return nil, fmt.Errorf("notificação não encontrada")
	}

	return notif, nil
}

func (r *NotificationRepositoryImpl) UpdateStatus(messageID string, status entity.NotificationStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	notif, exists := r.store[messageID]
	if !exists {
		return fmt.Errorf("notificação não encontrada")
	}

	notif.UpdateStatus(status)
	return nil
}
