# Setup Guide - Local Development

This guide will help you set up the Mill Management System backend for local development.

## Prerequisites

Before starting, ensure you have:

- **Go** 1.21+ ([Download](https://go.dev/dl/))
- **MySQL** 8.0+ ([Download](https://dev.mysql.com/downloads/))
- **Git** ([Download](https://git-scm.com/))
- **Docker** (optional, for containerized setup) ([Download](https://www.docker.com/))
- **Postman** or **Insomnia** (for testing API)

## Step 1: Clone Repository

```bash
git clone <repository-url>
cd mill-management-api
```

## Step 2: Install Go Dependencies

```bash
go mod download
go mod tidy
```

## Step 3: Set Up MySQL Database

### Option A: Using Docker (Recommended)

```bash
# Run MySQL in Docker
docker run --name mysql-mill \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=mill_management \
  -p 3306:3306 \
  -d mysql:8.0

# Verify it's running
docker ps
```

### Option B: Local MySQL Installation

```bash
# Create database
mysql -u root -p
```

```sql
CREATE DATABASE mill_management;
USE mill_management;
-- Schema will be created by migrations
EXIT;
```

## Step 4: Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` with your settings:

```env
# Database
DATABASE_URL=root:root@tcp(localhost:3306)/mill_management
DB_LOG_LEVEL=silent

# JWT
JWT_SECRET=your_super_secret_key_change_this_in_production
JWT_EXPIRE_HOURS=24

# Server
PORT=8080
ENV=development
LOG_LEVEL=info

# WhatsApp (Start with mock mode)
WHATSAPP_MODE=mock
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id
WHATSAPP_ACCESS_TOKEN=your_access_token

# Admin Operations
ADMIN_API_TOKEN=system_token_12345
```

**Important**: Change `JWT_SECRET` to a strong random string in production.

## Step 5: Run Database Migrations

```bash
# Run migrations (creates tables)
go run cmd/server/main.go migrate
```

This will:
- Create all required tables
- Set up indexes
- Initialize default roles

## Step 6: Start the Server

```bash
go run cmd/server/main.go
```

Expected output:
```
2026-12-09 10:30:45 INFO Starting Mill Management API...
2026-12-09 10:30:46 INFO Database connected successfully
2026-12-09 10:30:46 INFO Server running on :8080
```

## Step 7: Test the API

### Quick Health Check

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "timestamp": "2026-12-09T10:30:46Z"
}
```

### Create Admin User (First Time)

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin User",
    "email": "admin@mill.com",
    "phone": "9876543210",
    "password": "admin123",
    "role": "admin"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "admin123"
  }'
```

Response will include a JWT token:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "refreshToken": "eyJhbGciOiJIUzI1NiIs...",
  "expiresIn": 86400,
  "user": {
    "id": 1,
    "name": "Admin User",
    "email": "admin@mill.com",
    "role": "admin"
  }
}
```

## Step 8: Import Postman Collection (Optional)

1. Open Postman
2. Import the collection file: `docs/postman/mill-api.postman_collection.json`
3. Set environment variables in Postman
4. Start testing endpoints

## Development Workflow

### Run Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestAuthLogin ./internal/handlers
```

### Build Binary

```bash
# Build for current OS
go build -o bin/server cmd/server/main.go

# Run binary
./bin/server
```

### Format Code

```bash
# Format all Go files
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run
```

## Troubleshooting

### Database Connection Error

```
Error: connect to database failed: dial tcp 127.0.0.1:3306: connect: connection refused
```

**Solution**: 
- Ensure MySQL is running: `docker ps` or `mysql --version`
- Check DATABASE_URL in .env
- Verify MySQL is listening on port 3306

### Port Already in Use

```
Error: listen tcp :8080: bind: address already in use
```

**Solution**:
- Change PORT in .env to available port (e.g., 8081)
- Or kill process using port 8080: `lsof -i :8080` then `kill -9 <PID>`

### JWT Secret Not Set

```
Error: JWT_SECRET not configured
```

**Solution**:
- Ensure JWT_SECRET is set in .env
- Example: `JWT_SECRET=$(openssl rand -base64 32)`

### Dependencies Not Found

```
Error: package github.com/gin-gonic/gin not found
```

**Solution**:
```bash
go mod download
go mod tidy
go get -u ./...
```

## Next Steps

1. ✅ Local setup complete
2. 📖 Read [Architecture Overview](./ARCHITECTURE.md)
3. 🔐 Review [Authentication & RBAC](./AUTHENTICATION.md)
4. 📝 Check [API Documentation](./API.md)
5. 🛠️ Start [Development](./DEVELOPMENT.md)

## Docker Setup (Alternative)

If you prefer containerized local development:

```bash
# Build Docker image
docker build -t mill-api:latest .

# Run with docker-compose
docker-compose up -d

# Check logs
docker-compose logs -f api
```

See [docker-compose.yml](../docker-compose.yml) for multi-container setup.

---

**Setup Complete!** You're ready to start development. Continue with the [Development Guide](./DEVELOPMENT.md).
