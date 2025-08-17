package main

import (
	"app/internal/server"
	"log"
	"net/http"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "my app logger ", log.Flags())

	server := server.CreateServer(logger)

	err := http.ListenAndServe(server.Server.Addr, server.Server.Handler)
	if err != nil {
		logger.Fatal("ошибка при запуске сервера: " + err.Error())
	}
}
