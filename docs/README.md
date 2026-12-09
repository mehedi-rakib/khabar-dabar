# Mill Management System - Documentation

Welcome to the Mill Management System backend documentation. This system manages lunch tracking, pricing, payments, and notifications for mill office staff.

## 📚 Documentation Index

### Getting Started
- **[Setup Guide](./SETUP.md)** - Local development environment setup
- **[Architecture Overview](./ARCHITECTURE.md)** - System design and structure
- **[Quick Start](./QUICKSTART.md)** - Run the project in 5 minutes

### Development
- **[Development Guide](./DEVELOPMENT.md)** - Development workflow and best practices
- **[API Documentation](./API.md)** - Complete REST API endpoints reference
- **[Database Schema](./DATABASE.md)** - Database tables and relationships
- **[Authentication & RBAC](./AUTHENTICATION.md)** - JWT auth and role-based access control

### Configuration
- **[Environment Configuration](./CONFIGURATION.md)** - Setting up .env variables
- **[Deployment Guide](./DEPLOYMENT.md)** - Production deployment steps
- **[WhatsApp Integration](./WHATSAPP.md)** - WhatsApp API setup and testing

### Reference
- **[Project Structure](./PROJECT_STRUCTURE.md)** - Codebase organization
- **[Troubleshooting](./TROUBLESHOOTING.md)** - Common issues and solutions

---

## 🏗️ System Overview

**Mill Management System** is a backend service for managing:
- 🍽️ **Lunch Tracking** - Daily attendance tracking with automatic entries
- 💰 **Pricing Management** - Staff lunch prices and guest rates
- 💳 **Payment Processing** - Monthly billing and payment status tracking
- 📱 **Notifications** - WhatsApp alerts for cancellations and payments

### Tech Stack
- **Language**: Go 1.21+
- **Framework**: Gin Gonic
- **Database**: MySQL 8.0+
- **Authentication**: JWT tokens
- **Notifications**: WhatsApp Business API

### Architecture
```
Client (React Native/Web)
        ↓
   REST API (Gin)
        ↓
Database (MySQL)
        ↓
WhatsApp API / External Scheduler
```

---

## 🚀 Quick Links

| Need | Link |
|------|------|
| Set up local environment | [Setup Guide](./SETUP.md) |
| Understand the system | [Architecture](./ARCHITECTURE.md) |
| Start coding | [Development Guide](./DEVELOPMENT.md) |
| View all endpoints | [API Docs](./API.md) |
| Check database schema | [Database](./DATABASE.md) |
| Deploy to production | [Deployment](./DEPLOYMENT.md) |

---

## 📖 Key Concepts

### Roles
- **Admin**: Full system access, pricing management, user creation
- **Manager**: View team data, manage payments
- **Staff**: View personal data, cancel own lunch entries

### Workflow
1. Admin sets lunch pricing at the start of month
2. External scheduler creates lunch entries daily at 8 AM
3. Staff can view and cancel their lunch entries
4. Monthly billing auto-calculates at month end
5. WhatsApp notifications sent for cancellations

### Key Tables
- `users` - Staff members and admins
- `lunch_entries` - Daily lunch records
- `pricing` - Meal price configurations
- `payments` - Monthly billing records
- `whatsapp_messages` - Notification audit trail

---

## 🛠️ Development Workflow

```bash
# Clone and setup
git clone <repo>
cd mill-management-api
cp .env.example .env
# Edit .env with your settings

# Run locally
go run cmd/server/main.go

# Run tests
go test ./...

# Build Docker image
docker build -t mill-api .
```

---

## 📞 Support

For issues or questions, refer to:
- [Troubleshooting Guide](./TROUBLESHOOTING.md)
- [Development Guide](./DEVELOPMENT.md)
- Review the [API Documentation](./API.md)

---

**Version**: 1.0.0  
**Last Updated**: 2026-12-09  
**Maintained By**: Development Team
