# Workflow Approval System

A REST API backend for handling simple workflow approval systems with focus on **data consistency**, **concurrency handling**, and **clean architecture**.

## Tech Stack

- **Language**: Go 1.25
- **Framework**: GoFiber
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **ORM**: GORM
- **Documentation**: Swagger

## Quick Start

### Using Docker (Recommended)

```bash
# Clone repository
git clone https://github.com/arievrchmn/workflow-approval-go.git
cd workflow-approval-go

# Copy environment file
cp .env.example .env

# Run with Docker Compose
docker-compose up --build

# API will be running at http://localhost:3000
# Swagger docs at http://localhost:3000/swagger/index.html
```

### Manual Setup

_Redis and Postgres is required_

```bash
# 1. Setup PostgreSQL and Redis

# 2. Copy environment file
cp .env.example .env

# 3. Edit .env according to your local configuration

# 4. Run migration
psql -U postgres -d approval_system -f migrations/001_init_schema.sql

# 5. Install swag CLI
go install github.com/swaggo/swag/cmd/swag@latest

# 6. Generate swagger doc
swag init -g cmd/main.go -o docs

# 7. Run application
go run cmd/main.go
```

## Configuration

| Variable          | Default         | Description         |
| ----------------- | --------------- | ------------------- |
| `SERVER_PORT`     | 3000            | Application port    |
| `DB_HOST`         | localhost       | PostgreSQL host     |
| `DB_PORT`         | 5432            | PostgreSQL port     |
| `DB_USER`         | postgres        | PostgreSQL user     |
| `DB_PASSWORD`     | postgres        | PostgreSQL password |
| `DB_NAME`         | approval_system | Database name       |
| `REDIS_HOST`      | localhost       | Redis host          |
| `REDIS_PORT`      | 6379            | Redis port          |
| `IDEMPOTENCY_TTL` | 24h             | Idempotency key TTL |

## API Documentation

Swagger documentation is available at:

```
http://localhost:3000/swagger/index.html
```

### Endpoints Overview

#### Workflows

| Method | Endpoint                      | Description          |
| ------ | ----------------------------- | -------------------- |
| POST   | `/api/v1/workflows`           | Create workflow      |
| GET    | `/api/v1/workflows`           | List all workflows   |
| GET    | `/api/v1/workflows/:id`       | Get workflow by ID   |
| POST   | `/api/v1/workflows/:id/steps` | Add step to workflow |
| GET    | `/api/v1/workflows/:id/steps` | Get workflow steps   |

#### Requests

| Method | Endpoint                       | Description             |
| ------ | ------------------------------ | ----------------------- |
| POST   | `/api/v1/requests`             | Create approval request |
| GET    | `/api/v1/requests/:id`         | Get request detail      |
| POST   | `/api/v1/requests/:id/approve` | Approve request\*       |
| POST   | `/api/v1/requests/:id/reject`  | Reject request\*        |

\*Supports idempotency with `X-Idempotency-Key` header

#### Health Check

```
GET /health
```

## Example Requests

### 1. Create Workflow

```bash
curl -X POST http://localhost:3000/api/v1/workflows \
  -H "Content-Type: application/json" \
  -d '{"name": "Purchase Approval"}'
```

### 2. Add Steps

```bash
curl -X POST http://localhost:3000/api/v1/workflows/{id}/steps \
  -H "Content-Type: application/json" \
  -d '{"level": 1, "actor": "Manager", "conditions": {"min_amount": 1000000}}'
```

### 3. Create Request

```bash
curl -X POST http://localhost:3000/api/v1/requests \
  -H "Content-Type: application/json" \
  -d '{"workflow_id": "{workflow_id}", "amount": 1500000}'
```

### 4. Approve with Idempotency Key

```bash
curl -X POST http://localhost:3000/api/v1/requests/{id}/approve \
  -H "Content-Type: application/json" \
  -H "X-Idempotency-Key: unique-uuid-here" \
  -d '{"actor_id": "uuid-actor", "comment": "Approved"}'
```

## Design Decisions

### Concurrency Strategy

Uses a combination of 3 mechanisms to handle concurrent requests:

1. **Idempotency Key** (Redis) - Prevents duplicate requests from the same client
2. **Optimistic Locking** (Version field) - Prevents concurrent updates from different clients
3. **Database Transaction** - Ensures atomic operations

### Architecture

Clean Architecture with layers:

```
Handler → Service → Repository → Database
```

- **Handler**: HTTP request/response
- **Service**: Business logic & transaction
- **Repository**: Database operations

## Trade-offs

1. **Idempotency key must be unique**
   Clients are responsible for generating unique idempotency keys (recommend UUID). If keys are not properly generated (e.g., using sequential numbers), collisions may occur.

2. **Optimized for low contention**
   System uses optimistic locking which performs best when concurrent updates are rare. If version conflicts occur (409 error), clients should refresh to see the latest status.

## Testing

```bash
# Run all tests
go test -v ./tests/...
```

## Project Structure

```
approval-system/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── router/
│   ├── service/
│   └── validation/
├── shared/
│   ├── constants/
│   ├── errors/
│   ├── helper/
│   └── response/
├── pkg/
│   ├── database/
│   └── redis/
├── migrations/
├── tests/
├── docs/
├── docker-compose.yml
├── Dockerfile
└── README.md
```
