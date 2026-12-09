# Quick Start - 5 Minutes

Get the Mill Management API running locally in 5 minutes.

## Prerequisites

- Go 1.21+
- MySQL 8.0+ (or Docker)
- Git

## Step 1: Clone Repository (1 min)

```bash
git clone <repository-url>
cd mill-management-api
```

## Step 2: Set Up Database (1 min)

### Option A: Using Docker (Easiest)

```bash
docker run --name mysql-mill \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=mill_management \
  -p 3306:3306 \
  -d mysql:8.0
```

### Option B: Using Local MySQL

```bash
mysql -u root -p
```

```sql
CREATE DATABASE mill_management;
EXIT;
```

## Step 3: Configure Environment (1 min)

```bash
cp .env.example .env
```

Edit `.env`:
```env
DATABASE_URL=root:root@tcp(localhost:3306)/mill_management
JWT_SECRET=your_super_secret_key_here
PORT=8080
WHATSAPP_MODE=mock
```

## Step 4: Start Server (1 min)

```bash
# Download dependencies
go mod download

# Run migrations and start server
go run cmd/server/main.go
```

Expected output:
```
2026-12-09 10:30:46 INFO Starting Mill Management API...
2026-12-09 10:30:47 INFO Database connected successfully
2026-12-09 10:30:47 INFO Server running on :8080
```

## Step 5: Test API (1 min)

### Health Check
```bash
curl http://localhost:8080/health
```

### Create Admin User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin",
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

Save the `token` from response.

### Use API with Token
```bash
# Replace TOKEN with actual token from login response
curl -X GET http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer TOKEN"
```

---

## Done! 🎉

Your API is running. Next:
- 📖 Read [Documentation](./README.md)
- 🔧 Check [Setup Guide](./SETUP.md) for more details
- 📚 Review [API Docs](./API.md) for all endpoints

## Troubleshooting

### "Connection refused"
Database not running. Check Docker or MySQL.

```bash
# Docker: check if running
docker ps

# MySQL: check if running
mysql -u root -p -e "SELECT 1"
```

### "Database already exists"
Normal on second run. Tables already created.

### "Port already in use"
Change PORT in .env to 8081 or similar.

---

**Happy coding!** For more details, see [Setup Guide](./SETUP.md).
