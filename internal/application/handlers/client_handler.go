package handlers

import (
	"encoding/json"
	"net/http"

	"mundo-invest-client-management/internal/application/usecases"
	"mundo-invest-client-management/internal/domain/entities"
)

type ClientHandler struct {
	usecase *usecases.ClientService
}

func NewClientHandler(usecase *usecases.ClientService) *ClientHandler {
	return &ClientHandler{usecase: usecase}
}

func (h *ClientHandler) CreateClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req entities.CreateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	client, err := h.usecase.CreateClient(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(client)
}
