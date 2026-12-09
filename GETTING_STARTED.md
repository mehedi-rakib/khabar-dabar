# Getting Started - Backend Implementation (Phase 1) ✅

## ✨ What's Been Created

**Phase 1 (Foundation) - Complete!**

```
✅ Project Structure
✅ Configuration System (.env)
✅ Database Schema (6 tables)
✅ User Model & Authentication
✅ JWT Token Generation/Validation
✅ Password Hashing (bcrypt)
✅ Database Connection (GORM + MySQL)
✅ Authentication Service (Register, Login, Refresh)
✅ Auth Middleware & RBAC
✅ HTTP Handlers (Auth endpoints)
✅ Route Setup
✅ Docker & Docker Compose
✅ Error Handling
✅ Logging (Zap)
```

## Project Structure

```
.
├── cmd/server/main.go           ← Entry point
├── internal/
│   ├── config/                  ← Configuration management
│   ├── models/                  ← User, Auth DTOs
│   ├── auth/                    ← JWT, Password hashing
│   ├── middleware/              ← Auth, RBAC, Error handling
│   ├── handlers/                ← HTTP handlers
│   ├── service/                 ← Business logic
│   └── repository/              ← Database queries
├── migrations/                  ← SQL schema
├── Dockerfile                   ← Docker image
├── docker-compose.yml           ← Multi-container setup
├── go.mod                       ← Dependencies
└── docs/                        ← Full documentation (11 files)
```

## Quick Start (3 Steps)

### Option 1: Using Docker (Recommended)

```bash
# 1. Copy and configure environment
cp .env.example .env

# Edit .env if needed (or use defaults for Docker Compose)
# For VPS MySQL, update: DATABASE_URL=user:pass@tcp(your-vps-ip:3306)/mill_management

# 2. Build and start
docker-compose up -d

# 3. Verify server is running
curl http://localhost:8080/health
```

### Option 2: Local Development (Requires Go 1.21+)

```bash
# 1. Copy and configure environment
cp .env.example .env

# 2. Configure database connection (point to your VPS MySQL)
# Edit DATABASE_URL=root:password@tcp(your-vps-ip:3306)/mill_management

# 3. Download dependencies
go mod download

# 4. Run server
go run cmd/server/main.go
```

## Available Endpoints (Phase 1)

### Health Check
```bash
curl http://localhost:8080/health
```

### Authentication

**Register**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin User",
    "email": "admin@mill.com",
    "phone": "9876543210",
    "password": "Admin@123",
    "role": "admin"
  }'
```

**Login**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "Admin@123"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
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
}
```

**Refresh Token**
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refreshToken": "eyJhbGciOiJIUzI1NiIs..."
  }'
```

**Logout**
```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer <your_token>"
```

## Configuration

Edit `.env` to customize:

```env
# Database (configure for your VPS)
DATABASE_URL=root:password@tcp(your-vps-ip:3306)/mill_management

# JWT
JWT_SECRET=generate_a_strong_random_string
JWT_EXPIRE_HOURS=24

# Server
PORT=8080
ENV=development
LOG_LEVEL=debug

# WhatsApp (start with mock mode)
WHATSAPP_MODE=mock
```

## Database Setup

### Via Docker Compose
Database is auto-created with Docker Compose

### Via VPS MySQL (Recommended)
Execute the migration SQL manually:

```bash
mysql -u root -p mill_management < migrations/001_init_schema.sql
```

## Testing

### Health Check
```bash
curl http://localhost:8080/health
# Expected: {"status":"ok","version":"1.0.0","database":"connected"}
```

### Full Auth Flow
```bash
# 1. Register
TOKEN_RESP=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@mill.com",
    "phone": "9876543210",
    "password": "Test@123",
    "role": "staff"
  }')

# 2. Login
LOGIN_RESP=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@mill.com",
    "password": "Test@123"
  }')

# Extract token
TOKEN=$(echo $LOGIN_RESP | jq -r '.data.token')

# 3. Use token in protected endpoint
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users
```

## Next Phase (Phase 2)

Ready to build Phase 2 (Core Features):
- Lunch management endpoints
- Pricing management
- Payment tracking
- Automatic lunch creation

## Documentation

Full documentation available in `docs/`:
- **QUICKSTART.md** - 5-minute setup
- **SETUP.md** - Complete setup guide
- **API.md** - All endpoints reference
- **ARCHITECTURE.md** - System design
- **AUTHENTICATION.md** - Auth & RBAC details
- And more...

Start with: `docs/README.md`

## Troubleshooting

### "Connection refused"
Database not reachable. Check:
- VPS MySQL is running
- DATABASE_URL is correct
- Firewall allows access

### "Port 8080 already in use"
Change in .env: `PORT=8081`

### "Database already exists" (normal on restart)
Migrations are idempotent - safe to run multiple times

### "Invalid password format"
Password must have:
- At least 8 characters
- Uppercase letter
- Lowercase letter
- Number

Example: `Admin@123` ✅

## Key Features (Phase 1)

✅ **Authentication**
- Register with role-based defaults
- Login with JWT tokens
- Token refresh
- Logout support

✅ **Security**
- Password hashing with bcrypt
- JWT signature validation
- RBAC middleware
- Error handling

✅ **Database**
- 6 core tables
- Proper indexes
- Foreign key constraints
- Timestamps

✅ **API**
- Structured responses
- Error handling
- Health checks
- CORS support

## Ready to Deploy?

For production deployment, see: `docs/DEPLOYMENT.md`

---

**Phase 1 Complete!** ✨  
Next: Build Phase 2 or customize Phase 1 endpoints.

Questions? Check `docs/` for detailed guides.
