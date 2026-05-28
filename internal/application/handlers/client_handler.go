package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"

	"mundo-invest-client-management/internal/application/usecases"
	"mundo-invest-client-management/internal/domain/entities"
)

type ClientHandler struct {
	usecase *usecases.ClientUsecase
}

func NewClientHandler(usecase *usecases.ClientUsecase) *ClientHandler {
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

	// Validation
	if req.Nome == "" {
		http.Error(w, "nome is required", http.StatusBadRequest)
		return
	}
	if req.Email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}
	if !isValidEmail(req.Email) {
		http.Error(w, "invalid email format", http.StatusBadRequest)
		return
	}
	if req.TipoSolicitacao == "" {
		http.Error(w, "tipo_solicitacao is required", http.StatusBadRequest)
		return
	}
	if req.ValorPatrimonio <= 0 {
		http.Error(w, "valor_patrimonio must be greater than 0", http.StatusBadRequest)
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

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
