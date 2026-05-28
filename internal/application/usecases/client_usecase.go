package usecases

import (
	"errors"
	"mundo-invest-client-management/internal/domain/entities"
	"mundo-invest-client-management/internal/infra/database/repository"
	"mundo-invest-client-management/internal/infra/pipefy"
)

type ClientUsecase struct {
	repo          *repository.ClientRepository
	pipefyService *pipefy.PipefyService
}

func NewClientUsecase(repo *repository.ClientRepository, pipefyService *pipefy.PipefyService) *ClientUsecase {
	return &ClientUsecase{
		repo:          repo,
		pipefyService: pipefyService,
	}
}

func (s *ClientUsecase) CreateClient(req *entities.CreateClientRequest) (*entities.Client, error) {
	// Create client model
	client := &entities.Client{
		Nome:            req.Nome,
		Email:           req.Email,
		TipoSolicitacao: req.TipoSolicitacao,
		ValorPatrimonio: req.ValorPatrimonio,
		Status:          "Aguardando Análise",
	}

	// Save to local database
	if err := s.repo.Create(client); err != nil {
		return nil, err
	}

	// Simulate Pipefy card creation
	pipeID := "PIPE_ID_PLACEHOLDER" // In production, this would come from config
	cardID, err := s.pipefyService.SimulateCreateCard(client, pipeID)
	if err != nil {
		return nil, err
	}

	// Update client with card ID
	client.CardID = cardID

	return client, nil
}

func (s *ClientUsecase) ProcessWebhook(req *entities.WebhookRequest) error {
	// Check idempotency - has this event been processed?
	processed, err := s.repo.EventProcessed(req.EventID)
	if err != nil {
		return err
	}
	if processed {
		return errors.New("event already processed")
	}

	// Get client by email
	client, err := s.repo.GetByEmail(req.ClienteEmail)
	if err != nil {
		return errors.New("client not found")
	}

	// Apply business rule for priority
	var prioridade string
	if client.ValorPatrimonio >= 200000 {
		prioridade = "prioridade_alta"
	} else {
		prioridade = "prioridade_normal"
	}

	// Simulate Pipefy card update
	if err := s.pipefyService.SimulateUpdateCardFields(client.CardID, "Processado", prioridade); err != nil {
		return err
	}

	// Update local database
	if err := s.repo.UpdateStatusAndPriority(client.Email, "Processado", prioridade); err != nil {
		return err
	}

	// Mark event as processed
	if err := s.repo.MarkEventProcessed(req.EventID); err != nil {
		return err
	}

	return nil
}
