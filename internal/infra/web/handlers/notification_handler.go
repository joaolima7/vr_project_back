package handlers

import (
	"encoding/json"
	"net/http"

	"vr_project_back/internal/domain/usecases/notification_usecase"
	"vr_project_back/internal/infra/web/response"

	"github.com/go-chi/chi/v5"
)

type NotificationHandler struct {
	SendUseCase   *notification_usecase.SendNotificationUseCase
	StatusUseCase *notification_usecase.GetStatusUseCase
}

func NewNotificationHandler(
	sendUC *notification_usecase.SendNotificationUseCase,
	statusUC *notification_usecase.GetStatusUseCase,
) *NotificationHandler {
	return &NotificationHandler{
		SendUseCase:   sendUC,
		StatusUseCase: statusUC,
	}
}

func (h *NotificationHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	var input notification_usecase.SendNotificationInputDTO

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Corpo da requisição inválido!")
		return
	}

	if input.MessageContent == "" {
		response.BadRequest(w, "Conteudo da mensagem é obrigatório!")
		return
	}

	output, err := h.SendUseCase.Execute(input)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Accepted(w, "Notificação enfileirada!", output)
}

func (h *NotificationHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	messageID := chi.URLParam(r, "messageId")

	if messageID == "" {
		response.BadRequest(w, "ID da mensagem é obrigatório!")
		return
	}

	output, err := h.StatusUseCase.Execute(messageID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, "Status obtido com seucesso!", output)
}
