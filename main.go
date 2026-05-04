package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := new(log.Logger)
	s := server.Create(logger)
	if err := s.Server.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
