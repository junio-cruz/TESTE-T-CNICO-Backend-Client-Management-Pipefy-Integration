package handlers

import (
	"encoding/json"
	"mundo-invest-client-management/internal/application/usecases"
	"mundo-invest-client-management/internal/domain/entities"
	"net/http"
)

type WebhookHandler struct {
	usecase *usecases.ClientUsecase
}

func NewWebhookHandler(usecase *usecases.ClientUsecase) *WebhookHandler {
	return &WebhookHandler{usecase: usecase}
}

func (h *WebhookHandler) HandleCardUpdated(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req entities.WebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.usecase.ProcessWebhook(&req); err != nil {
		if err.Error() == "event already processed" {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "processed"})
}
