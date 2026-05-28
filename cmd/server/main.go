package main

import (
	"log"
	"mundo-invest-client-management/internal/application/handlers"
	"mundo-invest-client-management/internal/application/usecases"
	"mundo-invest-client-management/internal/infra/database"
	"mundo-invest-client-management/internal/infra/database/repository"
	"mundo-invest-client-management/internal/infra/pipefy"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	// Get database path from environment variable or use default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/clients.db"
	}

	// Initialize database
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// Initialize repository
	clientRepo := repository.NewClientRepository(database.DB)

	// Initialize services
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientUsecase(clientRepo, pipefyService)

	// Initialize handlers
	clientHandler := handlers.NewClientHandler(clientService)
	webhookHandler := handlers.NewWebhookHandler(clientService)

	// Setup router
	router := mux.NewRouter()

	// Register routes
	router.HandleFunc("/clientes", clientHandler.CreateClient).Methods("POST")
	router.HandleFunc("/webhooks/pipefy/card-updated", webhookHandler.HandleCardUpdated).Methods("POST")

	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s...", port)
	log.Fatal(http.ListenAndServe(port, router))
}
