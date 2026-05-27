package pipefy

import (
	"fmt"
	"mundo-invest-client-management/internal/domain/entities"
)

// PipefyService handles interactions with Pipefy GraphQL API
// This service structures the GraphQL mutations according to Pipefy's official documentation
type PipefyService struct {
	// In a real implementation, this would contain an HTTP client to call Pipefy's API
	// For this test, we structure the mutations without actually sending them
}

func NewPipefyService() *PipefyService {
	return &PipefyService{}
}

// CreateCardMutation returns the GraphQL mutation for creating a card in Pipefy
// Based on Pipefy's official documentation: https://api-docs.pipefy.com/reference/mutations/createCard/
//
// The mutation structure follows this pattern:
//
//	mutation {
//	  createCard(input: {
//	    pipe_id: "PIPE_ID"
//	    fields_attributes: [
//	      {field_id: "FIELD_ID", field_value: "VALUE"}
//	    ]
//	    parent_ids: []
//	  }) {
//	    card {
//	      id
//	      title
//	    }
//	  }
//	}
func (s *PipefyService) CreateCardMutation(client *entities.Client, pipeID string) string {
	mutation := fmt.Sprintf(`mutation {
  createCard(input: {
    pipe_id: "%s"
    fields_attributes: [
      {field_id: "nome", field_value: "%s"},
      {field_id: "email", field_value: "%s"},
      {field_id: "tipo_solicitacao", field_value: "%s"},
      {field_id: "valor_patrimonio", field_value: "%.2f"}
    ]
    parent_ids: []
  }) {
    card {
      id
      title
    }
  }
}`, pipeID, client.Nome, client.Email, client.TipoSolicitacao, client.ValorPatrimonio)

	return mutation
}

// UpdateCardFieldMutation returns the GraphQL mutation for updating a card field in Pipefy
// Based on Pipefy's official documentation: https://api-docs.pipefy.com/reference/mutations/updateCardField/
//
// The mutation structure follows this pattern:
//
//	mutation {
//	  updateCardField(input: {
//	    card_id: "CARD_ID"
//	    field_id: "FIELD_ID"
//	    new_value: "NEW_VALUE"
//	  }) {
//	    success
//	  }
//	}
func (s *PipefyService) UpdateCardFieldMutation(cardID, fieldID, newValue string) string {
	mutation := fmt.Sprintf(`mutation {
  updateCardField(input: {
    card_id: "%s"
    field_id: "%s"
    new_value: "%s"
  }) {
    success
  }
}`, cardID, fieldID, newValue)

	return mutation
}

// UpdateFieldsValuesMutation returns the GraphQL mutation for batch updating card fields in Pipefy
// Based on Pipefy's official documentation: https://api-docs.pipefy.com/reference/mutations/updateFieldsValues/
//
// This mutation allows updating up to 30 fields in a single API call
// The mutation structure follows this pattern:
//
//	mutation {
//	  updateFieldsValues(input: {
//	    card_id: "CARD_ID"
//	    fields: [
//	      {field_id: "FIELD_ID", new_value: "NEW_VALUE"}
//	    ]
//	  }) {
//	    success
//	  }
//	}
func (s *PipefyService) UpdateFieldsValuesMutation(cardID string, status, prioridade string) string {
	mutation := fmt.Sprintf(`mutation {
  updateFieldsValues(input: {
    card_id: "%s"
    fields: [
      {field_id: "status", new_value: "%s"},
      {field_id: "prioridade", new_value: "%s"}
    ]
  }) {
    success
  }
}`, cardID, status, prioridade)

	return mutation
}

// SimulateCreateCard simulates sending the createCard mutation to Pipefy
// In production, this would make an HTTP POST request to Pipefy's GraphQL endpoint
func (s *PipefyService) SimulateCreateCard(client *entities.Client, pipeID string) (string, error) {
	mutation := s.CreateCardMutation(client, pipeID)

	// In a real implementation, we would:
	// 1. Make an HTTP POST request to https://api.pipefy.com/graphql
	// 2. Send the mutation in the request body
	// 3. Parse the response and extract the card ID
	// 4. Return the card ID

	// For this test, we simulate a successful response
	simulatedCardID := fmt.Sprintf("card_%d", client.ID)

	// Log the mutation for demonstration purposes
	fmt.Printf("Pipefy createCard mutation (simulated):\n%s\n\n", mutation)

	return simulatedCardID, nil
}

// SimulateUpdateCardFields simulates sending the updateFieldsValues mutation to Pipefy
// In production, this would make an HTTP POST request to Pipefy's GraphQL endpoint
func (s *PipefyService) SimulateUpdateCardFields(cardID, status, prioridade string) error {
	mutation := s.UpdateFieldsValuesMutation(cardID, status, prioridade)

	// In a real implementation, we would:
	// 1. Make an HTTP POST request to https://api.pipefy.com/graphql
	// 2. Send the mutation in the request body
	// 3. Parse the response to confirm success

	// Log the mutation for demonstration purposes
	fmt.Printf("Pipefy updateFieldsValues mutation (simulated):\n%s\n\n", mutation)

	return nil
}
