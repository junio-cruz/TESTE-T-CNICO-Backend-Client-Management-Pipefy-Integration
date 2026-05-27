package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"mundo-invest-client-management/internal/application/handlers"
	"mundo-invest-client-management/internal/application/usecases"
	"mundo-invest-client-management/internal/domain/entities"
	"mundo-invest-client-management/internal/infra/database"
	"mundo-invest-client-management/internal/infra/database/repository"
	"mundo-invest-client-management/internal/infra/pipefy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB() {
	database.InitDB(":memory:")
}

func TestCreateClient(t *testing.T) {
	setupTestDB()
	defer database.CloseDB()

	clientRepo := repository.NewClientRepository(database.DB)
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientService(clientRepo, pipefyService)
	clientHandler := handlers.NewClientHandler(clientService)

	reqBody := entities.CreateClientRequest{
		Nome:            "João Silva",
		Email:           "joao.silva@example.com",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 250000,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/clientes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	clientHandler.CreateClient(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response entities.Client
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "João Silva", response.Nome)
	assert.Equal(t, "joao.silva@example.com", response.Email)
	assert.Equal(t, "Aguardando Análise", response.Status)
	assert.NotEmpty(t, response.CardID)
}

func TestCreateClientInvalidEmail(t *testing.T) {
	setupTestDB()
	defer database.CloseDB()

	clientRepo := repository.NewClientRepository(database.DB)
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientService(clientRepo, pipefyService)
	clientHandler := handlers.NewClientHandler(clientService)

	reqBody := entities.CreateClientRequest{
		Nome:            "João Silva",
		Email:           "invalid-email",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 250000,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/clientes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	clientHandler.CreateClient(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookCardUpdated(t *testing.T) {
	setupTestDB()
	defer database.CloseDB()

	clientRepo := repository.NewClientRepository(database.DB)
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientService(clientRepo, pipefyService)
	webhookHandler := handlers.NewWebhookHandler(clientService)

	// First, create a client
	createReq := entities.CreateClientRequest{
		Nome:            "João Silva",
		Email:           "joao.silva@example.com",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 250000,
	}
	client, err := clientService.CreateClient(&createReq)
	require.NoError(t, err)

	// Now process webhook
	webhookReq := entities.WebhookRequest{
		EventID:      "evt_123",
		CardID:       client.CardID,
		ClienteEmail: "joao.silva@example.com",
		Timestamp:    "2026-05-18T12:00:00Z",
	}

	body, _ := json.Marshal(webhookReq)
	req := httptest.NewRequest("POST", "/webhooks/pipefy/card-updated", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	webhookHandler.HandleCardUpdated(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify client was updated
	updatedClient, err := clientRepo.GetByEmail("joao.silva@example.com")
	require.NoError(t, err)
	assert.Equal(t, "Processado", updatedClient.Status)
	assert.Equal(t, "prioridade_alta", updatedClient.Prioridade)
}

func TestWebhookCardUpdatedLowPriority(t *testing.T) {
	setupTestDB()
	defer database.CloseDB()

	clientRepo := repository.NewClientRepository(database.DB)
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientService(clientRepo, pipefyService)
	webhookHandler := handlers.NewWebhookHandler(clientService)

	// Create a client with patrimonio < 200000
	createReq := entities.CreateClientRequest{
		Nome:            "Maria Santos",
		Email:           "maria.santos@example.com",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 150000,
	}
	client, err := clientService.CreateClient(&createReq)
	require.NoError(t, err)

	// Process webhook
	webhookReq := entities.WebhookRequest{
		EventID:      "evt_456",
		CardID:       client.CardID,
		ClienteEmail: "maria.santos@example.com",
		Timestamp:    "2026-05-18T12:00:00Z",
	}

	body, _ := json.Marshal(webhookReq)
	req := httptest.NewRequest("POST", "/webhooks/pipefy/card-updated", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	webhookHandler.HandleCardUpdated(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify client was updated with normal priority
	updatedClient, err := clientRepo.GetByEmail("maria.santos@example.com")
	require.NoError(t, err)
	assert.Equal(t, "Processado", updatedClient.Status)
	assert.Equal(t, "prioridade_normal", updatedClient.Prioridade)
}

func TestWebhookDuplicateEvent(t *testing.T) {
	setupTestDB()
	defer database.CloseDB()

	clientRepo := repository.NewClientRepository(database.DB)
	pipefyService := pipefy.NewPipefyService()
	clientService := usecases.NewClientService(clientRepo, pipefyService)
	webhookHandler := handlers.NewWebhookHandler(clientService)

	// Create a client
	createReq := entities.CreateClientRequest{
		Nome:            "João Silva",
		Email:           "joao.silva@example.com",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 250000,
	}
	client, err := clientService.CreateClient(&createReq)
	require.NoError(t, err)

	// Process webhook first time
	webhookReq := entities.WebhookRequest{
		EventID:      "evt_789",
		CardID:       client.CardID,
		ClienteEmail: "joao.silva@example.com",
		Timestamp:    "2026-05-18T12:00:00Z",
	}

	body, _ := json.Marshal(webhookReq)
	req := httptest.NewRequest("POST", "/webhooks/pipefy/card-updated", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	webhookHandler.HandleCardUpdated(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Try to process same event again (should fail with 409 Conflict)
	req2 := httptest.NewRequest("POST", "/webhooks/pipefy/card-updated", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()

	webhookHandler.HandleCardUpdated(w2, req2)
	assert.Equal(t, http.StatusConflict, w2.Code)
}
