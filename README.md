# Mundo Invest - Client Management & Pipefy Integration

Backend API for managing clients and their invested assets, with integration to Pipefy for process management.

## Features

- **Client Management**: Create and manage clients with their investment portfolios
- **Pipefy Integration**: GraphQL mutations for creating and updating cards in Pipefy
- **Webhook Processing**: Handle card update events from Pipefy with idempotency
- **Priority Rules**: Automatic priority assignment based on asset value (>= 200,000 = high priority)
- **Local Persistence**: SQLite database for local data storage
- **Automated Tests**: Comprehensive test coverage

## Project Structure

```
.
├── cmd/
│   └── server/
│       ├── main.go           # Application entry point
│       └── main_test.go      # Integration tests
├── internal/
│   ├── application/
│   │   ├── handlers/
│   │   │   ├── client_handler.go # HTTP handlers for client endpoints
│   │   │   └── webhook_handler.go # HTTP handlers for webhook endpoints
│   │   └── usecases/
│   │       └── client_usecase.go # Business logic for client operations
│   ├── domain/
│   │   └── entities/
│   │       └── client.go     # Domain entities
│   └── infra/
│       ├── database/
│       │   ├── database.go   # Database initialization and setup
│       │   └── repository/
│       │       └── client_repository.go # Database operations
│       └── pipefy/
│           └── pipefy_service.go # Pipefy GraphQL mutations
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Architecture Layers

The application follows a clean architecture with clear separation of concerns:

1. **Domain Entities**: Data structures representing clients and requests
2. **Repository Layer**: Database operations (SQLite)
3. **Use Cases Layer**: Business logic for client operations
4. **Infrastructure Layer**: External service integrations (Pipefy)
5. **Handler Layer**: HTTP request/response handling
6. **Database**: SQLite for local persistence

## Prerequisites

- Go 1.21 or higher
- Docker (optional, for containerized deployment)

## Local Execution

### Using Go directly

1. Install dependencies:
```bash
go mod download
```

2. Run the application:
```bash
go run cmd/server/main.go
```

The server will start on port 8080.

### Using Docker

1. Build and run with Docker Compose:
```bash
docker-compose up --build
```

The server will be available at http://localhost:8080

2. To run with SQLite management container (optional):
```bash
docker-compose --profile sqlite up --build
```

This will start both the application and a SQLite container for database management.

## Running Tests

Run all tests:
```bash
go test ./cmd/server/...
```

Run tests with coverage:
```bash
go test -cover ./cmd/server/...
```

## SQLite Database Management

### Accessing SQLite Container

If you started the application with the SQLite profile, you can access the SQLite container to query the database directly:

```bash
# Access the SQLite container
docker exec -it sqlite_client sqlite3 /data/clients.db
```

### Common SQLite Commands

Once inside the SQLite shell, you can run:

```sql
-- List all tables
.tables

-- View clients table structure
.schema clients

-- View all clients
SELECT * FROM clients;

-- View processed events
SELECT * FROM processed_events;

-- Count total clients
SELECT COUNT(*) FROM clients;

-- View clients by status
SELECT status, COUNT(*) FROM clients GROUP BY status;

-- Exit SQLite shell
.quit
```

### Direct SQLite Access (Without Docker)

You can also access the SQLite database directly if you have SQLite installed on your machine:

```bash
# Install SQLite (if not already installed)
# Ubuntu/Debian: sudo apt-get install sqlite3
# macOS: brew install sqlite3

# Access the database
sqlite3 ./data/clients.db
```

### Database Location

- **Docker**: `/root/data/clients.db` (mounted to `./data` on host)
- **Local**: `./clients.db` (when running with `go run`)
- **Environment Variable**: `DB_PATH` can be set to customize the database location

### Creating the Data Directory

Before running with Docker, ensure the data directory exists:

```bash
mkdir -p ./data
```

## API Endpoints

### 1. Create Client

**Endpoint**: `POST /clientes`

**Request Body**:
```json
{
  "cliente_nome": "João Silva",
  "cliente_email": "joao.silva@example.com",
  "tipo_solicitacao": "Atualização cadastral",
  "valor_patrimonio": 250000
}
```

**Example using curl**:
```bash
curl -X POST http://localhost:8080/clientes \
  -H "Content-Type: application/json" \
  -d '{
    "cliente_nome": "João Silva",
    "cliente_email": "joao.silva@example.com",
    "tipo_solicitacao": "Atualização cadastral",
    "valor_patrimonio": 250000
  }'
```

**Response** (201 Created):
```json
{
  "id": 1,
  "cliente_nome": "João Silva",
  "cliente_email": "joao.silva@example.com",
  "tipo_solicitacao": "Atualização cadastral",
  "valor_patrimonio": 250000,
  "status": "Aguardando Análise",
  "prioridade": "",
  "card_id": "card_1",
  "created_at": "2026-05-25T20:00:00Z",
  "updated_at": "2026-05-25T20:00:00Z"
}
```

### 2. Webhook - Card Updated

**Endpoint**: `POST /webhooks/pipefy/card-updated`

**Request Body**:
```json
{
  "event_id": "evt_123",
  "card_id": "card_456",
  "cliente_email": "joao.silva@example.com",
  "timestamp": "2026-05-18T12:00:00Z"
}
```

**Example using curl**:
```bash
curl -X POST http://localhost:8080/webhooks/pipefy/card-updated \
  -H "Content-Type: application/json" \
  -d '{
    "event_id": "evt_123",
    "card_id": "card_456",
    "cliente_email": "junio.cruz@example.com",
    "timestamp": "2026-05-18T12:00:00Z"
  }'
```

**Response** (200 OK):
```json
{
  "status": "processed"
}
```

**Duplicate Event Response** (409 Conflict):
```json
{
  "error": "event already processed"
}
```

## Pipefy GraphQL Mutations

The application structures GraphQL mutations according to Pipefy's official documentation:

### createCard Mutation

Located in `internal/infra/pipefy/pipefy_service.go` - `CreateCardMutation()`

```graphql
mutation {
  createCard(input: {
    pipe_id: "PIPE_ID"
    fields_attributes: [
      {field_id: "nome", field_value: "João Silva"},
      {field_id: "email", field_value: "joao.silva@example.com"},
      {field_id: "tipo_solicitacao", field_value: "Atualização cadastral"},
      {field_id: "valor_patrimonio", field_value: "250000.00"}
    ]
    parent_ids: []
  }) {
    card {
      id
      title
    }
  }
}
```

**Documentation Reference**: https://api-docs.pipefy.com/reference/mutations/createCard/

### updateFieldsValues Mutation

Located in `internal/infra/pipefy/pipefy_service.go` - `UpdateFieldsValuesMutation()`

```graphql
mutation {
  updateFieldsValues(input: {
    card_id: "card_456"
    fields: [
      {field_id: "status", new_value: "Processado"},
      {field_id: "prioridade", new_value: "prioridade_alta"}
    ]
  }) {
    success
  }
}
```

**Documentation Reference**: https://api-docs.pipefy.com/reference/mutations/updateFieldsValues/

## Business Rules

### Priority Assignment

- **High Priority** (`prioridade_alta`): When `valor_patrimonio` >= 200,000
- **Normal Priority** (`prioridade_normal`): When `valor_patrimonio` < 200,000

### Idempotency

Webhook events are tracked by `event_id` to prevent duplicate processing. Duplicate events return a 409 Conflict status.

## Production Architecture (AWS)

For production deployment on AWS, the following architecture is recommended:

### Components

1. **API Gateway**
   - REST API endpoint for client management
   - WebSocket or HTTP endpoint for webhooks
   - Request validation and routing

2. **AWS Lambda**
   - Serverless functions for:
     - Client creation handler
     - Webhook processing handler
   - Auto-scaling based on request volume
   - Pay-per-use pricing model

3. **Amazon DynamoDB**
   - NoSQL database for client data
   - Single-table design with composite keys
   - Built-in idempotency with conditional writes
   - Auto-scaling throughput

4. **Amazon RDS (PostgreSQL)**
   - Alternative relational database option
   - If complex queries and relationships are needed
   - Multi-AZ deployment for high availability

5. **AWS CloudWatch**
   - Logging and monitoring
   - Metrics for Lambda invocations
   - Alarm configuration for errors

6. **AWS SQS (Simple Queue Service)**
   - Decoupling webhook processing
   - Retry mechanism for failed events
   - Dead-letter queue for failed messages

### Architecture Flow

```
Client Request → API Gateway → Lambda (Create Client) → DynamoDB/RDS
                                              ↓
                                         Pipefy GraphQL API

Webhook → API Gateway → SQS → Lambda (Process Webhook) → DynamoDB/RDS
                                              ↓
                                         Pipefy GraphQL API
```

### Benefits

- **Scalability**: Lambda auto-scales based on traffic
- **Cost Efficiency**: Pay only for actual usage
- **High Availability**: Multi-AZ deployments and built-in redundancy
- **Security**: VPC isolation, IAM roles, encryption at rest
- **Monitoring**: CloudWatch integration for observability

### Deployment

Use AWS SAM or Terraform for infrastructure as code:
- Define Lambda functions, API Gateway, and DynamoDB tables
- CI/CD pipeline for automated deployments
- Environment-specific configurations (dev, staging, prod)

## Test Coverage

The application includes comprehensive tests covering:

1. **Client Creation**
   - Valid payload creation
   - Invalid email validation
   - Missing required fields

2. **Webhook Processing**
   - High priority assignment (patrimonio >= 200,000)
   - Normal priority assignment (patrimonio < 200,000)
   - Duplicate event idempotency

3. **Integration Tests**
   - End-to-end API testing
   - Database operations
   - Service layer logic

## Development

### Adding New Features

1. Add entities in `internal/domain/entities/`
2. Implement repository methods in `internal/infra/database/repository/`
3. Add business logic in `internal/application/usecases/`
4. Create HTTP handlers in `internal/application/handlers/`
5. Register routes in `cmd/server/main.go`
6. Write tests in `cmd/server/main_test.go`

### Code Style

- Follow Go best practices and idiomatic Go
- Use clear, descriptive variable names
- Add comments for complex logic
- Keep functions focused and small

## License

This project is part of a technical test for Mundo Invest.
