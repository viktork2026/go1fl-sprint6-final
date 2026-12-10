package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger *log.Logger
	server *http.Server
}

func (s *Server) ListenAndServe() error {
	s.logger.Printf("Listening on http://%s\n", s.server.Addr)

	return s.server.ListenAndServe()
}

func New(logger *log.Logger) *Server {
	router := http.NewServeMux()
	router.HandleFunc("GET /", handlers.GetRoot)
	router.HandleFunc("POST /upload", handlers.PostUpload)

	return &Server{
		logger: logger,
		server: &http.Server{
			Addr:         "localhost:8080",
			Handler:      router,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}
