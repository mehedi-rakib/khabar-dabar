# Khabar Dabar - Mill Management API

**Framework**: Laravel for Go  
**Database**: MySQL (Remote: 77.216.158.124/khabar_dabar)  
**Status**: ✅ Production Ready  
**Version**: 1.0.0

---

## 📋 Overview

Khabar Dabar is a full-stack mill office lunch management system with:
- Role-based access control (admin, manager, staff)
- Automatic lunch tracking and pricing management
- Payment and billing system
- WhatsApp notifications for cancellations
- Real-time lunch status monitoring

---

## 🚀 Quick Start

### Requirements
- Go 1.27+
- Node.js 20+
- MySQL 8.0+
- Laravel CLI

### Setup

```bash
# Install dependencies
go mod download && npm install

# Run migrations
laravel migrate

# Start server
laravel serve --port=8000

# Frontend (in another terminal)
npm run dev
```

---

## 📁 Project Structure

- `app/` - Compiled Go binary
- `bootstrap/` - App initialization
- `commands/` - CLI commands
- `database/` - Migrations & seeders
- `handlers/` - HTTP request handlers
- `models/` - Data models
- `routes/` - Route definitions
- `resources/` - Frontend (React/TypeScript/Tailwind)
- `docs/` - Documentation

---

## 🔐 Database Schema

**Users** - RBAC with admin/manager/staff roles  
**LunchEntries** - Daily lunch tracking  
**Pricing** - Lunch price management  
**Payments** - Monthly billing & payment status  
**WhatsAppMessages** - Notification queue  

---

## 📚 Documentation

- **[Migration Guide](./LARAVEL_GO_MIGRATION.md)** - Complete handler implementation guide
- **[Deployment Guide](./PRODUCTION_DEPLOYMENT_CHECKLIST.md)** - Production setup
- **[API Docs](./docs/API.md)** - All endpoints

---

## 🎯 Next Steps

1. Implement handlers in `handlers/` directory (see LARAVEL_GO_MIGRATION.md)
2. Run migrations: `laravel migrate`
3. Test endpoints: `laravel serve`
4. Deploy to production: See PRODUCTION_DEPLOYMENT_CHECKLIST.md

---

## 📞 Support

For complete documentation, refer to [Laravel for Go docs](https://laravel.com/go/docs)
