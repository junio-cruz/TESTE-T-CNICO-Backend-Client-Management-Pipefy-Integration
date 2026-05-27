package repository

import (
	"database/sql"
	"mundo-invest-client-management/internal/domain/entities"
	"time"
)

type ClientRepository struct {
	DB *sql.DB
}

func NewClientRepository(db *sql.DB) *ClientRepository {
	return &ClientRepository{DB: db}
}

func (r *ClientRepository) Create(client *entities.Client) error {
	query := `
		INSERT INTO clients (nome, email, tipo_solicitacao, valor_patrimonio, status, card_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	result, err := r.DB.Exec(query,
		client.Nome,
		client.Email,
		client.TipoSolicitacao,
		client.ValorPatrimonio,
		client.Status,
		client.CardID,
		now,
		now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	client.ID = int(id)
	client.CreatedAt = now
	client.UpdatedAt = now
	return nil
}

func (r *ClientRepository) GetByEmail(email string) (*entities.Client, error) {
	query := `SELECT id, nome, email, tipo_solicitacao, valor_patrimonio, status, prioridade, card_id, created_at, updated_at FROM clients WHERE email = ?`

	row := r.DB.QueryRow(query, email)

	var client entities.Client
	var prioridade sql.NullString

	err := row.Scan(
		&client.ID,
		&client.Nome,
		&client.Email,
		&client.TipoSolicitacao,
		&client.ValorPatrimonio,
		&client.Status,
		&prioridade,
		&client.CardID,
		&client.CreatedAt,
		&client.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if prioridade.Valid {
		client.Prioridade = prioridade.String
	} else {
		client.Prioridade = ""
	}

	return &client, nil
}

func (r *ClientRepository) UpdateStatusAndPriority(email, status, prioridade string) error {
	query := `
		UPDATE clients 
		SET status = ?, prioridade = ?, updated_at = ?
		WHERE email = ?
	`

	_, err := r.DB.Exec(query, status, prioridade, time.Now(), email)
	return err
}

func (r *ClientRepository) EventProcessed(eventID string) (bool, error) {
	query := `SELECT COUNT(*) FROM processed_events WHERE event_id = ?`

	var count int
	err := r.DB.QueryRow(query, eventID).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *ClientRepository) MarkEventProcessed(eventID string) error {
	query := `INSERT INTO processed_events (event_id, processed_at) VALUES (?, ?)`

	_, err := r.DB.Exec(query, eventID, time.Now())
	return err
}
