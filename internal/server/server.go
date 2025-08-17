package server

import (
	"app/internal/handlers"
	"log"
	"net/http"
	"time"
)

type Server struct {
	Server http.Server
	Logger *log.Logger
}

func CreateServer(logger *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HandleMain)
	mux.HandleFunc("/upload", handlers.HandleUpload)

	server := http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 15,
	}

	return &Server{
		server,
		logger,
	}
}
