package main

import (
	"log"

	"vr_project_back/config"
	"vr_project_back/config/di"
)

func main() {
	cfg, err := config.LoadConfig("config/.env")
	if err != nil {
		log.Fatalf("Erro ao carregar configs: %v", err)
	}

	app, err := di.InitializeApp(cfg)
	if err != nil {
		log.Fatalf("Error na inicializacao das dependecias: %v", err)
	}
	defer app.RabbitMQ.Close()

	if err := app.Consumer.Start(); err != nil {
		log.Fatalf("Error ao iniciar consumer: %v", err)
	}

	if err := app.Server.Start(); err != nil {
		log.Fatalf("Error ao iniciar servidor: %v", err)
	}
}
