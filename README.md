# TableLink Backend - Ingredient & Item Management

This is the backend service for the TableLink Back-Office application, built with Go and Fiber.

## 🏗 Architecture
- **Clean Architecture**: Decoupled layers (Entity, Repository, Usecase, Delivery).
- **Dual Protcols**:
  - **HTTP (Fiber)**: RESTful API for frontend communication.
  - **gRPC**: Internal service communication for managing item-ingredient relationships.
- **Database**: PostgreSQL using `pgx` for native SQL performance.

## 🚀 Getting Started

### Prerequisites
- Go 1.21 or higher
- PostgreSQL database

### Installation
1.  Navigate to the backend directory:
    ```bash
    cd backend
    ```
2.  Install dependencies:
    ```bash
    go mod tidy
    ```
3.  Configure environment variables:
    Create a `.env` file based on `.env.example`:
    ```env
    DB_HOST=localhost
    DB_PORT=5432
    DB_USER=postgres
    DB_PASSWORD=postgres
    DB_NAME=tablelink
    DB_SSLMODE=disable
    HTTP_PORT=8080
    GRPC_PORT=50051
    ```

### Running the Server
```bash
go run ./cmd/main.go
```

## 🧪 Testing
Run the unit tests for use cases:
```bash
go test ./internal/usecase/... -v -cover
```

## 📡 API Endpoints
- `GET /api/v1/ingredients`: List ingredients (paginated)
- `POST /api/v1/ingredients`: Create ingredient
- `GET /api/v1/items`: List items with ingredients
- `POST /api/v1/items`: Create item with ingredient mapping
- ... (Check Bruno collection for full list)
