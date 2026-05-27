package usecases

import (
	"errors"
	"mundo-invest-client-management/internal/domain/entities"
	"mundo-invest-client-management/internal/infra/database/repository"
	"mundo-invest-client-management/internal/infra/pipefy"
	"regexp"
)

type ClientService struct {
	repo          *repository.ClientRepository
	pipefyService *pipefy.PipefyService
}

func NewClientService(repo *repository.ClientRepository, pipefyService *pipefy.PipefyService) *ClientService {
	return &ClientService{
		repo:          repo,
		pipefyService: pipefyService,
	}
}

func (s *ClientService) CreateClient(req *entities.CreateClientRequest) (*entities.Client, error) {
	// Validation
	if req.Nome == "" {
		return nil, errors.New("nome is required")
	}
	if req.Email == "" {
		return nil, errors.New("email is required")
	}
	if !isValidEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}
	if req.TipoSolicitacao == "" {
		return nil, errors.New("tipo_solicitacao is required")
	}
	if req.ValorPatrimonio <= 0 {
		return nil, errors.New("valor_patrimonio must be greater than 0")
	}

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

func (s *ClientService) ProcessWebhook(req *entities.WebhookRequest) error {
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

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
