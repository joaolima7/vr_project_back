package server

import (
	"fmt"
	"log"
	"net/http"

	"vr_project_back/config"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	router *chi.Mux
	config *config.Config
}

func NewServer(router *chi.Mux, cfg *config.Config) *Server {
	return &Server{
		router: router,
		config: cfg,
	}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.config.ServerPort)
	log.Printf("Server iniciado porta: %s", s.config.ServerPort)
	return http.ListenAndServe(addr, s.router)
}
