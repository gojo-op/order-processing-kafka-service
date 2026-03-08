# Order Processing System with Go + Gin + PostgreSQL + Kafka

A lightweight, beginner-friendly order processing system demonstrating Kafka as a message queue with producers and consumers. Built with clean architecture principles and industry-standard practices.

## 🚀 Features

- **Clean Architecture**: Separation of concerns with handlers, services, and repositories
- **Event-Driven**: Kafka integration for asynchronous order processing
- **Database**: PostgreSQL with proper migrations and foreign key constraints
- **Caching**: Redis integration for performance optimization
- **RESTful API**: Comprehensive endpoints for order management
- **Docker Support**: Full containerization with Docker Compose
- **Comprehensive Testing**: In-memory and Docker integration testing
- **Error Handling**: Robust error responses and validation
- **Logging**: Structured logging with middleware

## 🏗️ Architecture

```
cmd/
├── api/          # Main application entry point
└── test/         # In-memory testing version

internal/
├── config/       # Configuration management
├── database/     # Database connection handling
├── handlers/     # HTTP request handlers
├── kafka/        # Kafka producer/consumer
├── middleware/   # HTTP middleware
├── models/       # Data models and DTOs
├── repositories/ # Data access layer
└── services/     # Business logic layer

migrations/       # Database migrations
scripts/          # Utility scripts
```

## 📋 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/orders` | Create new order |
| GET | `/api/v1/orders` | Get all orders |
| GET | `/api/v1/orders/:id` | Get order by ID |
| PUT | `/api/v1/orders/:id/status` | Update order status |
| GET | `/api/v1/customers/:customerId/orders` | Get orders by customer |

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL 15
- **Message Queue**: Apache Kafka
- **Caching**: Redis
- **Containerization**: Docker & Docker Compose
- **Testing**: Go testing with testify

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Docker & Docker Desktop
- Git

### 1. Clone the Repository
```bash
git clone https://github.com/gojo-op/order-processing-kafka-service.git
cd order-processing-kafka-service
```

### 2. Environment Setup
Copy the example environment file:
```bash
cp .env.example .env
```

Edit `.env` with your local configuration:
```env
# Server Configuration
SERVER_PORT=8080
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=order_processing

# Kafka Configuration
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=order-events

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
```

### 3. Run with Docker (Recommended)
```bash
# Start all services
docker-compose up -d

# Check service health
docker-compose ps

# View logs
docker-compose logs -f app
```

### 4. Run Locally (Development)
```bash
# Install dependencies
go mod download

# Run database migrations
go run cmd/api/main.go

# Run in-memory test version
go run cmd/test/main.go
```

## 🧪 Testing

### In-Memory Testing
```bash
# Run the in-memory test version
go run cmd/test/main.go

# Test with provided scripts
./scripts/test_api.sh
```

### Docker Integration Testing
```bash
# Start all services
docker-compose up -d

# Run comprehensive tests
./scripts/test_api.sh
```

### Manual API Testing
```bash
# Health check
curl http://localhost:8080/health

# Create order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust_123",
    "items": [
      {
        "product_id": "prod_456",
        "quantity": 2,
        "unit_price": 29.99
      }
    ],
    "currency": "USD"
  }'
```

## 📊 Order Status Flow

```
PENDING → CONFIRMED → PROCESSING → SHIPPED → DELIVERED
   ↓         ↓           ↓          ↓          ↓
CANCELLED CANCELLED  CANCELLED  CANCELLED  COMPLETED
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Application port | `8080` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `order_processing` |
| `KAFKA_BROKERS` | Kafka broker addresses | `localhost:9092` |
| `KAFKA_TOPIC` | Kafka topic name | `order-events` |
| `REDIS_HOST` | Redis host | `localhost` |
| `REDIS_PORT` | Redis port | `6379` |

### Docker Configuration

The `docker-compose.yml` file includes:
- PostgreSQL with health checks
- Kafka with Zookeeper
- Redis with persistence
- Application with dependency management

## 🏗️ Clean Architecture Principles

This project follows clean architecture principles:

1. **Dependency Inversion**: Dependencies point inward
2. **Separation of Concerns**: Clear layer boundaries
3. **Interface Segregation**: Small, focused interfaces
4. **Single Responsibility**: Each component has one responsibility
5. **Testability**: Easy to test with mocks and stubs

## 📝 Database Schema

### Tables
- **customers**: Customer information
- **products**: Product catalog
- **orders**: Order headers
- **order_items**: Order line items

### Relationships
- Orders belong to customers
- Order items belong to orders and products
- Foreign key constraints ensure data integrity

## 🔄 Kafka Events

### Order Events
- `order.created`: New order created
- `order.status.updated`: Order status changed

### Event Structure
```json
{
  "order_id": "uuid",
  "customer_id": "string",
  "status": "string",
  "timestamp": "2025-01-01T00:00:00Z"
}
```

## 🚨 Error Handling

The application implements comprehensive error handling:
- **Validation Errors**: 400 Bad Request
- **Not Found**: 404 Not Found
- **Server Errors**: 500 Internal Server Error
- **Database Errors**: Proper transaction rollback
- **Kafka Errors**: Graceful degradation

## 📈 Performance

### Response Times
- Health Check: ~47ms
- Order Creation: ~1.1s (includes DB + Kafka)
- Order Retrieval: ~4-58ms
- Status Update: ~1.1s (includes Kafka event)

### Scalability
- Horizontal scaling with multiple Kafka consumers
- Database connection pooling
- Redis caching for frequently accessed data

## 🔒 Security Considerations

For production deployment:
- Add authentication and authorization
- Use environment-specific secrets management
- Implement rate limiting
- Add request validation and sanitization
- Use HTTPS/TLS encryption

## 🚀 Deployment

### Production Deployment
1. Set up PostgreSQL cluster
2. Configure Kafka cluster
3. Set up Redis cluster
4. Use container orchestration (Kubernetes)
5. Implement monitoring and alerting
6. Set up CI/CD pipelines

### Monitoring
- Application logs with structured logging
- Database query performance monitoring
- Kafka consumer lag monitoring
- System health checks

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For issues and questions:
1. Check the test reports (`TEST_REPORT.md`, `DOCKER_TEST_REPORT.md`)
2. Review the logs
3. Open an issue on GitHub

## 📚 Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Framework](https://github.com/gin-gonic/gin)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Apache Kafka Documentation](https://kafka.apache.org/documentation/)
- [Docker Documentation](https://docs.docker.com/)