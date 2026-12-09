# Development Guide

Best practices and workflows for developing the Mill Management API.

## Development Setup

### Prerequisites
- Go 1.21+
- MySQL 8.0+
- Git
- Code editor (VS Code, GoLand, etc.)

### Initial Setup

```bash
# Clone repository
git clone <repo>
cd mill-management-api

# Install dependencies
go mod download
go mod tidy

# Copy environment file
cp .env.example .env

# Start database
docker run -d --name mysql-mill \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=mill_management \
  -p 3306:3306 \
  mysql:8.0

# Run migrations
go run cmd/server/main.go migrate

# Start server
go run cmd/server/main.go
```

---

## Project Structure

```
internal/
├── auth/           # JWT token handling
├── config/         # Configuration management
├── handlers/       # HTTP request handlers (routes)
├── middleware/     # HTTP middleware (auth, logging)
├── models/         # Data structures
├── repository/     # Database queries (DAL)
└── service/        # Business logic

pkg/
├── utils/          # Helper functions
└── whatsapp/       # WhatsApp integration

cmd/
└── server/
    └── main.go     # Application entry point

migrations/         # Database migrations
tests/             # Test files
```

### Layer Responsibilities

**Handlers** (internal/handlers/)
- Parse HTTP requests
- Validate input
- Call services
- Format responses

**Services** (internal/service/)
- Business logic
- Data processing
- Call repositories
- External integrations

**Repository** (internal/repository/)
- Database queries
- GORM ORM operations
- No business logic

**Models** (internal/models/)
- Data structures
- API DTOs
- Database models

---

## Coding Standards

### Code Style

Follow Go conventions:

```bash
# Format code
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run --deadline=5m

# Fix common issues
go fix ./...
```

### Naming Conventions

| Type | Convention | Example |
|------|-----------|---------|
| Variables | camelCase | `userId`, `totalAmount` |
| Constants | UPPER_SNAKE | `MAX_RETRIES`, `API_TIMEOUT` |
| Functions | PascalCase | `GetUser()`, `CalculateTotal()` |
| Packages | lowercase | `auth`, `handlers` |
| Interfaces | PascalCase | `UserRepository` |
| Private methods | camelCase | `hashPassword()` |

### Comments

```go
// Good: Explains WHY
// calculateBillingWithDiscount applies 5% discount for early payment
func calculateBilling(amount float64) float64 {
  return amount * 0.95
}

// Bad: Explains WHAT (obvious from code)
// multiply amount by 0.95
func calculateBilling(amount float64) float64 {
  return amount * 0.95
}
```

### Error Handling

```go
// Good: Specific error handling
if err != nil {
  log.Error("Failed to fetch user", zap.Error(err))
  return nil, fmt.Errorf("user fetch failed: %w", err)
}

// Bad: Generic error handling
if err != nil {
  return nil, err
}
```

---

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/lunch-cancellation
```

Branch naming convention: `feature/`, `bugfix/`, `chore/`, etc.

### 2. Make Changes

```bash
# Edit files
# Test locally: curl, Postman, etc.
```

### 3. Run Tests

```bash
# Unit tests
go test ./internal/service/...

# Integration tests
go test ./tests/integration/...

# All tests with coverage
go test -cover ./...
```

### 4. Commit Changes

```bash
git add .
git commit -m "feat: add lunch cancellation with WhatsApp notification"
```

Commit message format:
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation
- `test:` - Tests
- `chore:` - Maintenance

### 5. Push and Create PR

```bash
git push origin feature/lunch-cancellation
```

Create Pull Request on GitHub with:
- Descriptive title
- Detailed description
- Screenshots/examples (if UI related)
- Testing steps

### 6. Code Review

- Address review comments
- Push updates to same branch
- Squash commits if needed: `git rebase -i`

### 7. Merge to Main

```bash
# After approval
git checkout main
git pull origin main
git merge --no-ff feature/lunch-cancellation
git push origin main
```

---

## Testing

### Unit Tests

Test individual functions and methods:

```go
// File: internal/service/lunch_service_test.go

func TestCancelLunch(t *testing.T) {
  // Arrange
  lunch := &models.LunchEntry{ID: 1}
  service := NewLunchService()
  
  // Act
  err := service.CancelLunch(lunch)
  
  // Assert
  assert.NoError(t, err)
  assert.True(t, lunch.Cancelled)
}
```

### Integration Tests

Test multiple components together:

```go
// File: tests/integration/lunch_test.go

func TestCancelLunchFlow(t *testing.T) {
  // Setup: Create user, lunch entry
  user := createTestUser()
  lunch := createTestLunch(user.ID)
  
  // Test API endpoint
  resp := testRequest(t, "POST", "/api/v1/lunch/"+lunch.ID+"/cancel", nil)
  
  // Verify: Check database, WhatsApp message
  assert.Equal(t, 200, resp.StatusCode)
  verifyLunchCancelled(t, lunch.ID)
  verifyWhatsappMessageQueued(t, user.ID)
}
```

### Test Helpers

Create helper functions for common test setup:

```go
// File: tests/helpers.go

func setupTestDB(t *testing.T) *gorm.DB {
  // Create test database
  // Run migrations
  // Return database connection
}

func createTestUser(t *testing.T, role string) *models.User {
  // Create user in test database
  // Return user
}

func testRequest(t *testing.T, method, path string, body interface{}) *http.Response {
  // Create HTTP request
  // Send to test server
  // Return response
}
```

### Run All Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run specific test
go test -run TestCancelLunch ./internal/service

# Run with race detector
go test -race ./...
```

---

## Debugging

### Logging

Use structured logging:

```go
import "go.uber.org/zap"

// Create logger
logger, _ := zap.NewProduction()
defer logger.Sync()

// Log with context
logger.Info("User logged in",
  zap.String("email", user.Email),
  zap.String("role", user.Role),
)

logger.Error("Database error",
  zap.Error(err),
  zap.String("query", "SELECT * FROM users"),
)
```

### Debug HTTP Requests

```bash
# View request/response with curl
curl -v http://localhost:8080/api/v1/users

# View request headers
curl -i http://localhost:8080/api/v1/users

# View request body
curl -X POST -d '{"name":"test"}' http://localhost:8080/api/v1/users
```

### Debug Database Queries

Enable SQL query logging in .env:

```env
DB_LOG_LEVEL=debug  # See all queries
```

Output:
```
[2026-12-09 10:30:45] SELECT * FROM users WHERE id = 1
[2026-12-09 10:30:46] INSERT INTO lunch_entries (user_id, date) VALUES (1, 2026-12-09)
```

### Breakpoint Debugging

Using VS Code + Go extension:

```go
// Set breakpoint by clicking left of line number
func cancelLunch(id string) error {
  lunch, _ := db.GetLunch(id)  // ← Click here to set breakpoint
  lunch.Cancelled = true
  return db.Save(lunch)
}
```

Then run with debugger:
```bash
# Press F5 in VS Code or run
dlv debug ./cmd/server/main.go
```

---

## Common Development Tasks

### Add New Endpoint

1. **Create handler** (internal/handlers/lunch.go):
```go
func (h *Handler) CancelLunch(c *gin.Context) {
  id := c.Param("id")
  // Parse request
  // Call service
  // Return response
}
```

2. **Register route** (internal/handlers/routes.go):
```go
func setupRoutes(router *gin.Engine, h *Handler) {
  api := router.Group("/api/v1")
  api.POST("/lunch/:id/cancel", h.CancelLunch)
}
```

3. **Add service logic** (internal/service/lunch_service.go):
```go
func (s *LunchService) CancelLunch(id string, reason string) error {
  // Business logic
}
```

4. **Add repository query** (internal/repository/lunch_repo.go):
```go
func (r *LunchRepo) UpdateLunch(lunch *models.LunchEntry) error {
  return r.db.Save(lunch).Error
}
```

5. **Write tests**
6. **Document API** (docs/API.md)

### Add Database Migration

1. Create migration file:
```bash
# File: migrations/004_add_lunch_reason.sql
ALTER TABLE lunch_entries ADD COLUMN reason VARCHAR(255);
```

2. Run migrations:
```bash
go run cmd/server/main.go migrate
```

3. Update models:
```go
type LunchEntry struct {
  Reason string `gorm:"column:reason"`
}
```

### Add Configuration Variable

1. Add to .env.example:
```env
NEW_SETTING=default_value
```

2. Add to config.go:
```go
type Config struct {
  NewSetting string `env:"NEW_SETTING"`
}
```

3. Use in code:
```go
if config.NewSetting == "enabled" {
  // Do something
}
```

---

## Performance Tips

### Database Queries

```go
// ❌ Bad: N+1 query problem
users := getUsers()
for _, user := range users {
  payments := getPaymentsByUser(user.ID)  // Extra query per user
}

// ✅ Good: Eager loading
users := getUsers()
db.Preload("Payments").Find(&users)
```

### Caching

```go
// Cache expensive queries
var cachedPricing *Pricing
func GetCurrentPricing() *Pricing {
  if cachedPricing != nil {
    return cachedPricing
  }
  pricing := db.GetPricing()
  cachedPricing = pricing
  return pricing
}
```

### Connection Pooling

Already configured in GORM:
```env
DB_MAX_OPEN_CONNS=100  # Max concurrent connections
DB_MAX_IDLE_CONNS=10   # Max idle connections
```

---

## Troubleshooting

### Build Errors

```
go build: command not found
```
Install Go: https://go.dev/dl/

### Database Connection Errors

```bash
# Check MySQL is running
docker ps | grep mysql

# Check credentials in .env
cat .env | grep DATABASE_URL

# Test connection
mysql -u root -p -h localhost
```

### Module Not Found

```bash
go mod tidy
go mod download
```

### Port Already in Use

```bash
# Change port in .env
PORT=8081

# Or kill process on port 8080
lsof -i :8080
kill -9 <PID>
```

---

## Useful Commands

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Generate test mocks
mockgen -source=internal/repository/user.go -destination=tests/mocks/mock_user.go

# Build binary
go build -o bin/server cmd/server/main.go

# Run with specific environment
ENV=production go run cmd/server/main.go

# Clean build cache
go clean -cache
```

---

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Web Framework](https://gin-gonic.com/)
- [GORM ORM](https://gorm.io/)
- [Go Best Practices](https://golang.org/doc/effective_go.html)

---

**Next**: Deploy to [Production](./DEPLOYMENT.md)
