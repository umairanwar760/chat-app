package main

import (
	"github.com/umairanwar760/chat-app/internal/config"
	"github.com/umairanwar760/chat-app/internal/server"
	"log"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize and start server
	if err := server.Start(cfg); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
