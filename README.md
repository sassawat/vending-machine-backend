# Vending Machine Backend API

A Golang backend API server for a Vending Machine system using Gin framework and PostgreSQL database.

## Tech Stack

- **Language**: Golang (Go 1.24+)
- **Framework**: Gin (github.com/gin-gonic/gin)
- **Database**: PostgreSQL 16
- **ORM**: GORM (gorm.io/gorm)
- **Migration**: GORM AutoMigrate
- **Testing**: Go testing package + testify
- **Environment**: Docker support
- **Validation**: go-playground/validator
- **UUID**: google/uuid

## Project Structure

```
vending-machine-backend/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── database/
│   │   ├── postgres.go            # Database connection
│   │   └── migrations.go         # Database migrations
│   ├── models/
│   │   ├── product.go           # Product model
│   │   ├── money_stock.go       # MoneyStock model
│   │   └── transaction.go       # Transaction model
│   ├── repositories/
│   │   ├── product_repository.go
│   │   ├── money_repository.go
│   │   └── transaction_repository.go
│   ├── services/
│   │   ├── product_service.go
│   │   ├── change_calculator.go   # Core business logic
│   │   └── transaction_service.go
│   ├── handlers/
│   │   ├── product_handler.go     # Customer product endpoints
│   │   ├── transaction_handler.go # Purchase endpoints
│   │   ├── admin_product_handler.go
│   │   ├── admin_money_handler.go
│   │   └── admin_transaction_handler.go
│   ├── middleware/
│   │   ├── cors.go
│   │   ├── logger.go
│   │   └── error_handler.go
│   └── dto/
│       ├── request.go             # Request DTOs
│       └── response.go            # Response DTOs
├── pkg/
│   └── utils/
│       └── response.go            # Standard API response format
├── tests/
│   ├── unit/
│   │   ├── change_calculator_test.go
│   │   ├── product_service_test.go
│   │   └── transaction_service_test.go
│   └── integration/
│       └── api_test.go
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Features

### Product Management
- CRUD operations for products
- Stock management
- Price validation
- Image URL support

### Transaction Management
- Purchase products with exact change calculation
- Money stock management
- Transaction history
- Support for Thai denominations (1, 5, 10, 20, 50, 100, 500, 1000)

### Money Stock Management
- Real-time stock tracking
- Admin refill capabilities
- Change calculation algorithm
- Support for coins and banknotes

## API Endpoints

### Customer APIs (Public)

#### Products
- `GET /api/v1/products` - List available products (stock > 0)

#### Money Status
- `GET /api/v1/money/status` - Get current money stock status

#### Transactions
- `POST /api/v1/transactions/validate` - Validate purchase before commit
- `POST /api/v1/transactions/purchase` - Execute purchase transaction

### Admin APIs

#### Product Management
- `GET /api/v1/admin/products` - List all products
- `POST /api/v1/admin/products` - Create new product
- `GET /api/v1/admin/products/:id` - Get product by ID
- `PUT /api/v1/admin/products/:id` - Update product
- `DELETE /api/v1/admin/products/:id` - Delete product

#### Money Stock Management
- `GET /api/v1/admin/money` - List all money stocks
- `PUT /api/v1/admin/money/:id` - Update money stock quantity
- `POST /api/v1/admin/money/refill` - Bulk refill money stocks

#### Transaction History
- `GET /api/v1/admin/transactions` - List all transactions (with pagination)
- `GET /api/v1/admin/transactions/:id` - Get transaction detail

### Health Check
- `GET /health` - Health check endpoint

## Core Business Logic

### Change Calculator Algorithm

The system implements a greedy algorithm for change calculation:

1. Calculate change = amountPaid - productPrice
2. If change < 0, return error "insufficient payment"
3. If change == 0, return empty breakdown
4. Use greedy algorithm with denominations: [1000, 500, 100, 50, 20, 10, 5, 1]
5. For each denomination (descending):
   - Calculate how many needed
   - Check available stock
   - Use minimum of (needed, available)
   - Deduct from remaining change
6. If remaining > 0 after all denominations, return error "cannot provide exact change"
7. Return breakdown

### Transaction Flow

1. **BEGIN DATABASE TRANSACTION**
2. Lock and get product (FOR UPDATE)
3. Validate stock > 0
4. Validate amountPaid >= price
5. Lock and get money stocks (FOR UPDATE)
6. Calculate change using ChangeCalculator
7. Deduct product stock by 1
8. Update money stocks:
   - Add inserted money to stocks
   - Deduct change from stocks
9. Create transaction record
10. **COMMIT**

## Database Schema

### Products Table
```sql
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK (price > 0),
    stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    image_url VARCHAR(500),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Money Stocks Table
```sql
CREATE TABLE money_stocks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    denomination INTEGER NOT NULL UNIQUE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('coin', 'banknote')),
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Transactions Table
```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID REFERENCES products(id),
    product_name VARCHAR(255) NOT NULL,
    product_price DECIMAL(10, 2) NOT NULL,
    amount_paid DECIMAL(10, 2) NOT NULL,
    change_returned DECIMAL(10, 2) NOT NULL,
    change_breakdown JSONB,
    status VARCHAR(20) NOT NULL CHECK (status IN ('success', 'failed', 'cancelled')),
    error_message TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP
);
```

## Getting Started

### Prerequisites
- Go 1.24+
- PostgreSQL 16
- Docker (optional)

### Local Development

1. Clone the repository:
```bash
git clone <repository-url>
cd vending-machine-backend
```

2. Setup development environment:
```bash
make dev-setup
```

3. Update `.env` file with your database credentials.

4. Run the application:
```bash
make run
```

### Docker Development

1. Build and run with Docker Compose:
```bash
make docker-up
```

This will start:
- PostgreSQL database on port 5432
- API server on port 8080

### Available Commands

```bash
# Build the application
make build

# Run locally
make run

# Run tests
make test

# Run tests with coverage
make test-coverage

# Docker commands
make docker-up
make docker-down
make docker-build

# Development setup
make dev-setup
```

## Environment Variables

Create a `.env` file with the following variables:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=vending_machine
DB_SSLMODE=disable

# Server
SERVER_PORT=8080
GIN_MODE=debug

# CORS
ALLOWED_ORIGINS=http://localhost:3000

# Logging
LOG_LEVEL=debug
```

## API Examples

### Validate Purchase
```bash
curl -X POST http://localhost:8080/api/v1/transactions/validate \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "uuid-here",
    "money_inserted": {
      "100": 1,
      "20": 1
    }
  }'
```

### Execute Purchase
```bash
curl -X POST http://localhost:8080/api/v1/transactions/purchase \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "uuid-here",
    "money_inserted": {
      "100": 1,
      "20": 1
    }
  }'
```

### Create Product (Admin)
```bash
curl -X POST http://localhost:8080/api/v1/admin/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Coca Cola",
    "price": 20.00,
    "stock": 10,
    "image_url": "https://example.com/coke.jpg"
  }'
```

## Testing

Run tests with:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

## Error Handling

The API uses standard HTTP status codes and returns consistent error responses:

```json
{
  "success": false,
  "error": "Error message"
}
```

Common errors:
- `400 Bad Request` - Validation errors
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server errors

## Logging

The application uses structured logging with JSON format. All transactions are logged with:
- Request/response details
- Error messages with context
- Performance metrics

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License.
