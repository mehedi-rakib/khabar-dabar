# Environment Configuration

Complete guide to configuring the Mill Management API using environment variables.

## Configuration File (.env)

The API uses a `.env` file (at project root) to load configuration. This file is **NOT** committed to git for security reasons.

### Setup

```bash
# 1. Copy example file
cp .env.example .env

# 2. Edit .env with your values
nano .env
```

### File Location
```
mill-management-api/
├── .env                 # ← Your configuration (Git ignored)
├── .env.example         # ← Template file (committed to Git)
└── ...
```

---

## Configuration Variables

### Database Configuration

#### DATABASE_URL (Required)
MySQL connection string.

**Format**: `user:password@tcp(host:port)/database`

**Examples**:
```env
# Local MySQL
DATABASE_URL=root:password@tcp(localhost:3306)/mill_management

# Docker MySQL
DATABASE_URL=root:root@tcp(mysql:3306)/mill_management

# Cloud MySQL (AWS RDS)
DATABASE_URL=admin:SecurePass123@tcp(prod-mysql.xxxxx.us-east-1.rds.amazonaws.com:3306)/mill_management
```

**Components**:
| Component | Example | Description |
|-----------|---------|-------------|
| User | root | MySQL username |
| Password | password | MySQL password |
| Host | localhost | Server hostname |
| Port | 3306 | MySQL port |
| Database | mill_management | Database name |

#### DB_LOG_LEVEL (Optional)
GORM logging level for database queries.

```env
# Development: see all queries
DB_LOG_LEVEL=debug

# Production: only errors and slow queries
DB_LOG_LEVEL=warn

# Options: silent, error, warn, info, debug
DB_LOG_LEVEL=info
```

#### DB_MAX_IDLE_CONNS (Optional)
Maximum number of idle database connections.

```env
# Default: 10
DB_MAX_IDLE_CONNS=10
```

#### DB_MAX_OPEN_CONNS (Optional)
Maximum number of open database connections.

```env
# Default: 100
DB_MAX_OPEN_CONNS=100
```

---

### JWT Configuration

#### JWT_SECRET (Required)
Secret key for signing JWT tokens. Must be strong and unique.

```env
# Generate a strong secret (Linux/Mac)
# openssl rand -base64 32

# Example (DO NOT USE - generate your own):
JWT_SECRET=TjhkL5pQ2wN7xM9kL3bY8vC1dE4fG5hI6jK7mN8oP9qR0sT1uV2wX3yZ4aB5cD6eF7gH8iJ9kL0mN1oP2qR3sT4uV5wX6yZ7aB8cD9eF0gH1iJ2kL3mN4oP5q
JWT_SECRET=$(openssl rand -base64 32)
```

**Security Notes**:
- Must be at least 32 characters
- Use random, non-predictable string
- Store securely (don't commit to Git)
- Rotate periodically in production
- If compromised, all tokens become invalid

#### JWT_EXPIRE_HOURS (Optional)
How long access tokens are valid (in hours).

```env
# Development: longer expiry for testing
JWT_EXPIRE_HOURS=24

# Production: shorter expiry for security
JWT_EXPIRE_HOURS=24

# Common options: 1, 2, 4, 8, 12, 24
JWT_EXPIRE_HOURS=24
```

#### JWT_REFRESH_EXPIRE_DAYS (Optional)
How long refresh tokens are valid (in days).

```env
# Default: 7 days
JWT_REFRESH_EXPIRE_DAYS=7

# Production: shorter for security
JWT_REFRESH_EXPIRE_DAYS=7
```

---

### Server Configuration

#### PORT (Optional)
Port the API server listens on.

```env
# Default: 8080
PORT=8080

# Production: use 8080 and reverse proxy (nginx/Apache)
PORT=8080

# Development: different port if 8080 in use
PORT=8081
```

#### ENV (Optional)
Environment name (development, staging, production).

```env
# Options: development, staging, production
ENV=development

# Controls logging verbosity and error details
ENV=production
```

#### LOG_LEVEL (Optional)
Application logging level.

```env
# Development: verbose logging
LOG_LEVEL=debug

# Production: only important events
LOG_LEVEL=info

# Options: debug, info, warn, error
LOG_LEVEL=info
```

#### CORS_ALLOWED_ORIGINS (Optional)
Comma-separated list of allowed origins for CORS.

```env
# Development: allow all
CORS_ALLOWED_ORIGINS=*

# Production: specific domains
CORS_ALLOWED_ORIGINS=https://app.mill.com,https://admin.mill.com,https://mobile.mill.com

# Local development with React Native
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8081
```

#### REQUEST_TIMEOUT_SECONDS (Optional)
Request timeout in seconds.

```env
# Default: 30 seconds
REQUEST_TIMEOUT_SECONDS=30

# Short timeout: fail fast
REQUEST_TIMEOUT_SECONDS=10

# Long timeout: allow slow operations
REQUEST_TIMEOUT_SECONDS=60
```

---

### WhatsApp Configuration

#### WHATSAPP_MODE (Required)
Operating mode for WhatsApp integration.

```env
# Development: log messages instead of sending
WHATSAPP_MODE=mock

# Production: send real messages
WHATSAPP_MODE=real

# Options: mock, real
WHATSAPP_MODE=mock
```

#### WHATSAPP_BUSINESS_ACCOUNT_ID (Required if mode=real)
Your WhatsApp Business Account ID.

```env
# Get from WhatsApp Business Platform
WHATSAPP_BUSINESS_ACCOUNT_ID=1234567890123456
```

#### WHATSAPP_ACCESS_TOKEN (Required if mode=real)
WhatsApp API access token.

```env
# Get from WhatsApp Business Platform
# Format: Long string starting with EAA...
WHATSAPP_ACCESS_TOKEN=EAAmN5MjqZ1gBAOZCiRf7WZAsJYnI7AXtKqjJdNcVRH8ZATZBpZCE4BxKLZA3ZCZA2D7mZBZA1kS8I4Z4g8QnuQC0U0PjSZCJZCw7LD9NPq5FCZA6
```

#### WHATSAPP_API_VERSION (Optional)
WhatsApp API version to use.

```env
# Default: v18.0
WHATSAPP_API_VERSION=v18.0

# Check for latest: https://developers.facebook.com/docs/whatsapp/cloud-api/reference
WHATSAPP_API_VERSION=v18.0
```

#### WHATSAPP_RETRY_MAX_ATTEMPTS (Optional)
Maximum retry attempts for failed messages.

```env
# Default: 3
WHATSAPP_RETRY_MAX_ATTEMPTS=3

# Allow more retries for important messages
WHATSAPP_RETRY_MAX_ATTEMPTS=5
```

#### WHATSAPP_RETRY_DELAY_SECONDS (Optional)
Initial delay between retries (exponential backoff).

```env
# Default: 60 seconds
WHATSAPP_RETRY_DELAY_SECONDS=60

# Faster retries for development
WHATSAPP_RETRY_DELAY_SECONDS=5
```

---

### Admin Operations

#### ADMIN_API_TOKEN (Required)
Token for system/scheduler API calls (bypasses normal auth).

```env
# Generate a strong token
# openssl rand -base64 32
ADMIN_API_TOKEN=YjhkL5pQ2wN7xM9kL3bY8vC1dE4fG5hI6jK7mN8oP9qR0sT1uV2wX3yZ4aB5cD6eF7
```

**Used by**:
- External scheduler calling `/admin/lunch-automation/create`
- Cron jobs calling `/payments/calculate`
- System operations that don't require user auth

**Security**:
- Keep secret like JWT_SECRET
- Use in Authorization header: `Authorization: Bearer <ADMIN_API_TOKEN>`
- Rotate periodically

---

### Email Configuration (Future)

#### SMTP_HOST (Optional)
SMTP server for sending emails.

```env
# Gmail SMTP
SMTP_HOST=smtp.gmail.com

# SendGrid
SMTP_HOST=smtp.sendgrid.net

# AWS SES
SMTP_HOST=email-smtp.us-east-1.amazonaws.com
```

#### SMTP_PORT (Optional)
SMTP server port.

```env
# TLS
SMTP_PORT=587

# SSL
SMTP_PORT=465

# Plain (not recommended)
SMTP_PORT=25
```

#### SMTP_USERNAME (Optional)
SMTP authentication username.

```env
SMTP_USERNAME=your-email@gmail.com
```

#### SMTP_PASSWORD (Optional)
SMTP authentication password.

```env
# Gmail: use app-specific password
# SendGrid: use API key
# AWS SES: use SMTP username/password
SMTP_PASSWORD=xxxx xxxx xxxx xxxx
```

---

## Complete .env Example

```env
################################
# Database Configuration
################################
DATABASE_URL=root:root@tcp(localhost:3306)/mill_management
DB_LOG_LEVEL=debug
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100

################################
# JWT Configuration
################################
JWT_SECRET=generate_a_strong_random_string_here_using_openssl_rand
JWT_EXPIRE_HOURS=24
JWT_REFRESH_EXPIRE_DAYS=7

################################
# Server Configuration
################################
PORT=8080
ENV=development
LOG_LEVEL=debug
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8081
REQUEST_TIMEOUT_SECONDS=30

################################
# WhatsApp Configuration
################################
WHATSAPP_MODE=mock
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id_here
WHATSAPP_ACCESS_TOKEN=your_access_token_here
WHATSAPP_API_VERSION=v18.0
WHATSAPP_RETRY_MAX_ATTEMPTS=3
WHATSAPP_RETRY_DELAY_SECONDS=60

################################
# Admin Operations
################################
ADMIN_API_TOKEN=generate_a_strong_random_string_here

################################
# Optional: Email Configuration
################################
# SMTP_HOST=smtp.gmail.com
# SMTP_PORT=587
# SMTP_USERNAME=your-email@gmail.com
# SMTP_PASSWORD=your-app-password
```

---

## Environment-Specific Configurations

### Development

```env
ENV=development
LOG_LEVEL=debug
DB_LOG_LEVEL=debug
WHATSAPP_MODE=mock
JWT_EXPIRE_HOURS=24
PORT=8080
CORS_ALLOWED_ORIGINS=*
```

**Characteristics**:
- Full logging and debugging
- Mock external services
- Longer token expiry for testing
- Loose CORS restrictions

### Staging

```env
ENV=staging
LOG_LEVEL=info
DB_LOG_LEVEL=warn
WHATSAPP_MODE=mock
JWT_EXPIRE_HOURS=12
PORT=8080
CORS_ALLOWED_ORIGINS=https://staging.mill.com
```

**Characteristics**:
- Production-like configuration
- Reduced logging
- Real database
- Mock WhatsApp for safety
- Tighter CORS restrictions

### Production

```env
ENV=production
LOG_LEVEL=warn
DB_LOG_LEVEL=error
WHATSAPP_MODE=real
JWT_EXPIRE_HOURS=4
PORT=8080
CORS_ALLOWED_ORIGINS=https://app.mill.com,https://admin.mill.com
REQUEST_TIMEOUT_SECONDS=10
```

**Characteristics**:
- Minimal logging
- Real external services
- Short token expiry
- Strict CORS restrictions
- Short request timeout

---

## Loading Configuration

The API automatically loads configuration in this order:

1. Environment variables from `.env` file
2. System environment variables (override .env)
3. Default values (if not set)

**Example**:
```bash
# .env file
DATABASE_URL=localhost:3306

# Or system environment (overrides .env)
export DATABASE_URL=production-server:3306

# Or command line
DATABASE_URL=production-server:3306 go run cmd/server/main.go
```

---

## Validation

Configuration is validated at startup:

```bash
# Valid configuration
$ go run cmd/server/main.go
✓ Configuration loaded successfully
✓ Database connected
✓ Server running on :8080

# Invalid configuration
$ go run cmd/server/main.go
✗ Error: JWT_SECRET not configured
✗ Please set JWT_SECRET in .env or environment
```

---

## Secret Management Best Practices

### 1. Never Commit Secrets
```bash
# .gitignore
.env
.env.local
*.env

# ✅ DO: Keep .env.example with placeholders
# ❌ DON'T: Commit .env with actual secrets
```

### 2. Use Secret Management in Production

**AWS Secrets Manager**:
```bash
aws secretsmanager get-secret-value --secret-id mill-api-secrets
```

**HashiCorp Vault**:
```bash
vault kv get secret/mill-api
```

**Docker Secrets**:
```bash
docker secret create jwt_secret jwt_secret.txt
```

### 3. Rotate Secrets Regularly

- Change JWT_SECRET: Requires all users to login again
- Change ADMIN_API_TOKEN: Update external schedulers
- Change database password: Update DATABASE_URL

### 4. Use Strong Passwords

```bash
# Generate secure passwords
openssl rand -base64 32

# Example: strong password
XyZa9bC2dEf3gHi4jK5lMn6oPq7rSt8uVwXyZaBcDeFgHiJkLmNoPqRsTuVwXyZa
```

---

**Next**: Learn about [Deployment](./DEPLOYMENT.md)
