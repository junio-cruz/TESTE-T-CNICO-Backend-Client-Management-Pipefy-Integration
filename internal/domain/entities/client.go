package entities

import "time"

type Client struct {
	ID              int       `json:"id"`
	Nome            string    `json:"cliente_nome"`
	Email           string    `json:"cliente_email"`
	TipoSolicitacao string    `json:"tipo_solicitacao"`
	ValorPatrimonio float64   `json:"valor_patrimonio"`
	Status          string    `json:"status"`
	Prioridade      string    `json:"prioridade"`
	CardID          string    `json:"card_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateClientRequest struct {
	Nome            string  `json:"cliente_nome"`
	Email           string  `json:"cliente_email"`
	TipoSolicitacao string  `json:"tipo_solicitacao"`
	ValorPatrimonio float64 `json:"valor_patrimonio"`
}

type WebhookRequest struct {
	EventID      string `json:"event_id"`
	CardID       string `json:"card_id"`
	ClienteEmail string `json:"cliente_email"`
	Timestamp    string `json:"timestamp"`
}
