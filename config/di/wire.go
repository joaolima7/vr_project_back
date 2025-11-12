//go:build wireinject
// +build wireinject

package di

import (
	"vr_project_back/config"
	notificationRepo "vr_project_back/internal/data/repositories/notification"
	"vr_project_back/internal/domain/repositories/notification"
	"vr_project_back/internal/domain/usecases/notification_usecase"
	"vr_project_back/internal/infra/messaging"
	"vr_project_back/internal/infra/web/handlers"
	"vr_project_back/internal/infra/web/routes"
	"vr_project_back/internal/infra/web/server"

	"github.com/google/wire"
)

type App struct {
	Server   *server.Server
	RabbitMQ *messaging.RabbitMQConnection
	Consumer *messaging.Consumer
}

func InitializeApp(cfg *config.Config) (*App, error) {
	wire.Build(
		messaging.NewRabbitMQConnection,
		wire.FieldsOf(new(*messaging.RabbitMQConnection), "Channel"),
		messaging.NewPublisher,
		messaging.NewConsumer,

		notificationRepo.NewNotificationRepositoryImpl,
		wire.Bind(new(notification.NotificationRepository), new(*notificationRepo.NotificationRepositoryImpl)),
		wire.Bind(new(notification_usecase.MessagePublisher), new(*messaging.Publisher)),

		notification_usecase.NewSendNotificationUseCase,
		notification_usecase.NewGetStatusUseCase,

		handlers.NewNotificationHandler,
		routes.SetupRoutes,
		server.NewServer,

		wire.Struct(new(App), "*"),
	)

	return &App{}, nil
}
