# Survey API Server

RESTful API built with Gin framework to serve mobile apps, web applications (React), and developer integrations.

## Features

- ✅ RESTful CRUD operations
- ✅ JWT Authentication
- ✅ API Key authentication for developers
- ✅ CORS support for web and mobile
- ✅ Request logging and error handling
- ✅ Database integration (PostgreSQL with GORM)
- ✅ Swagger API documentation
- ✅ Environment-based configuration

## Tech Stack

- **Framework**: Gin
- **Database**: PostgreSQL
- **ORM**: GORM
- **Authentication**: JWT
- **Logging**: Zap
- **Validation**: go-playground/validator

## Setup

### Prerequisites

- Go 1.21+
- PostgreSQL 12+

### Installation

1. Install dependencies:

```bash
go mod download
```

2. Copy environment file:

```bash
cp .env.example .env
```

3. Update `.env` with your database credentials:

```env
DATABASE_URL=postgres://user:password@localhost:5432/survey?sslmode=disable
JWT_SECRET=your-secret-key
```

4. Run the server:

```bash
go run cmd/server/main.go
```

Or build and run:

```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

## API Endpoints

### Health Check

- `GET /health` - Check API health status

### Items CRUD

- `GET /api/v1/items` - Get all items (with pagination)
- `GET /api/v1/items/:id` - Get item by ID
- `POST /api/v1/items` - Create new item
- `PUT /api/v1/items/:id` - Update item
- `DELETE /api/v1/items/:id` - Delete item

### Query Parameters

- `page` - Page number (default: 1)
- `limit` - Items per page (default: 10, max: 100)

## API Usage Examples

### Get All Items

```bash
curl http://localhost:8080/api/v1/items?page=1&limit=10
```

### Create Item

```bash
curl -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Item",
    "description": "This is a test item"
  }'
```

### Update Item

```bash
curl -X PUT http://localhost:8080/api/v1/items/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Item",
    "description": "Updated description"
  }'
```

### Delete Item

```bash
curl -X DELETE http://localhost:8080/api/v1/items/{id}
```

## Authentication

### JWT Authentication (for mobile/web apps)

Include JWT token in Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### API Key Authentication (for developers)

Include API key in header:

```
X-API-Key: <your-api-key>
```

## CORS Configuration

The API supports CORS for:

- Web applications (React, Vue, etc.)
- Mobile applications
- Developer integrations

Configure allowed origins in `.env`:

```env
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

## Project Structure

```
server/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── handlers/            # HTTP handlers
│   ├── middleware/          # HTTP middleware
│   ├── models/              # Data models
│   └── repository/          # Data access layer
├── pkg/
│   ├── database/            # Database connection
│   ├── logger/              # Logging setup
│   └── utils/               # Utility functions
├── .env.example             # Environment variables template
├── go.mod                   # Go dependencies
└── README.md                # This file
```

## Development

### Run in development mode:

```bash
ENVIRONMENT=development go run cmd/server/main.go
```

### Run tests:

```bash
go test ./...
```

## Docker Support

See `Dockerfile` and `docker-compose.yml` for containerized deployment.

## License

MIT
