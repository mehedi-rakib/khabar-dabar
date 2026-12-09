# Production Deployment Checklist ✅

**Status**: PRODUCTION READY  
**Version**: 1.0.0  
**Date**: 2026-12-09  
**Last Updated**: Post-Review Improvements Applied

---

## ✅ Code Quality & Security

### Pre-Deployment Code Review
- [x] All API endpoints validated
- [x] Business logic verified
- [x] Database queries checked
- [x] Authentication/Authorization implemented
- [x] Error handling in place
- [x] Rate limiting added
- [x] Request ID tracking added
- [x] Security headers configured
- [x] RBAC enforcement added
- [x] Inactive user validation added

### Security Improvements Applied
- [x] First-user bootstrap + RBAC registration
- [x] Rate limiting (5 req/15min for auth, 100 req/min for API)
- [x] Inactive user check in token refresh
- [x] Request ID middleware for tracing
- [x] Security headers (X-Frame-Options, X-Content-Type-Options, XSS-Protection)
- [x] Database connection pooling
- [x] Proper password hashing (bcrypt-12)
- [x] JWT signature validation

---

## 📋 Pre-Deployment Steps

### 1. Database Preparation
```bash
# Backup production database
mysqldump -u root -p mill_management > backup_production_$(date +%Y%m%d).sql

# Apply migrations
mysql -u root -p mill_management < migrations/001_init_schema.sql

# Verify tables created
mysql -u root -p mill_management -e "SHOW TABLES;"

# Verify indexes
mysql -u root -p mill_management -e "SHOW INDEX FROM users;"
mysql -u root -p mill_management -e "SHOW INDEX FROM lunch_entries;"
```

### 2. Environment Configuration
```bash
# Production environment variables
export DATABASE_URL="user:pass@tcp(production-mysql:3306)/mill_management"
export JWT_SECRET=$(openssl rand -base64 32)
export ADMIN_API_TOKEN=$(openssl rand -base64 32)
export ENV="production"
export LOG_LEVEL="warn"
export PORT="8080"
export CORS_ALLOWED_ORIGINS="https://app.production.com,https://admin.production.com"
export REQUEST_TIMEOUT_SECONDS="10"
export WHATSAPP_MODE="real"
export WHATSAPP_BUSINESS_ACCOUNT_ID="your_account_id"
export WHATSAPP_ACCESS_TOKEN="your_access_token"

# Save to .env file (DO NOT commit)
# Keep secure backup of credentials
```

### 3. Build & Test
```bash
# Build Docker image
docker build -t mill-api:1.0.0 .

# Test image locally
docker run -e ENV=development mill-api:1.0.0

# Push to registry
docker push your-registry/mill-api:1.0.0

# Tag as latest
docker tag mill-api:1.0.0 your-registry/mill-api:latest
docker push your-registry/mill-api:latest
```

### 4. Load Testing
```bash
# Test with concurrent requests
# Use tool like Apache Bench or wrk

# Example: 100 concurrent users, 1000 requests
ab -n 1000 -c 100 http://localhost:8080/health

# Test auth endpoints
ab -n 100 -c 10 -p login.json -T 'application/json' \
  http://localhost:8080/api/v1/auth/login
```

---

## 🚀 Deployment Process

### Step 1: Pre-Deployment Verification
```bash
# Verify database connectivity
docker exec mill-api-container mysql -u root -p$DB_PASS -e "SELECT 1;"

# Check migrations executed
docker exec mill-api-container mysql -u root -p$DB_PASS -e "USE mill_management; SHOW TABLES;"

# Verify file permissions
ls -la /path/to/app/.env
# Should NOT be world-readable: -rw------- or -rw-r-----
```

### Step 2: Health Check Pre-Deployment
```bash
# Verify API starts
curl http://localhost:8080/health

# Test auth flow
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@mill.com","password":"TestPass123"}'

# Test rate limiting
for i in {1..10}; do curl http://localhost:8080/api/v1/auth/login; done
# Should see rate limit error on 6th+ request
```

### Step 3: Deploy
```bash
# Option A: Docker Compose
docker-compose -f docker-compose.yml up -d

# Option B: Kubernetes
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml

# Option C: Systemd
systemctl start mill-api
```

### Step 4: Post-Deployment Verification
```bash
# Check logs
docker logs -f mill-api

# Monitor for errors
journalctl -u mill-api -f

# Health check
curl https://api.production.com/health

# Response should be:
# {"status":"ok","version":"1.0.0","database":"connected","uptime":X}

# Test full auth flow
TOKEN=$(curl -s -X POST https://api.production.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@mill.com","password":"TestPass123"}' | jq -r '.data.token')

echo "Token: $TOKEN"

# Verify token works
curl -H "Authorization: Bearer $TOKEN" https://api.production.com/api/v1/users
```

---

## 📊 Production Monitoring Setup

### Logging
```bash
# Centralize logs to CloudWatch/ELK
# Configure in docker-compose.yml or systemd

# Example: tail logs
docker logs -f mill-api --tail 100

# Parse logs for errors
docker logs mill-api | grep ERROR
docker logs mill-api | grep "FAIL"
```

### Metrics to Monitor
- API response time (should be < 200ms)
- Error rate (should be < 1%)
- Database connection pool usage
- Memory usage
- CPU usage
- Uptime

### Alerts to Configure
```
✓ CPU > 80% → page on-call
✓ Memory > 85% → page on-call
✓ Error rate > 5% → alert
✓ Response time > 500ms → alert
✓ Database disconnected → page on-call
✓ API crashed → page on-call
✓ Disk space < 10% → alert
```

---

## 🔄 Rollback Plan

### If Issues Occur
```bash
# Stop current version
docker-compose stop api

# Restore database from backup
mysql -u root -p mill_management < backup_production_YYYYMMDD.sql

# Start previous version
docker tag your-registry/mill-api:0.9.0 mill-api:latest
docker-compose up -d api

# Verify working
curl https://api.production.com/health
```

### Rollback Triggers
- Error rate > 10%
- Response time > 2 seconds
- Database query failures
- Authentication failures > 50%
- Crashes/panic

---

## 🛡️ Security Hardening

### Network Security
```bash
# Configure firewall (UFW)
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP (redirect only)
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable

# Setup reverse proxy (Nginx)
# See docs/DEPLOYMENT.md for Nginx config
```

### HTTPS/SSL
```bash
# Generate certificate (Let's Encrypt)
sudo certbot certonly --standalone -d api.production.com

# Renew every 90 days
sudo certbot renew --dry-run
```

### Database Security
```bash
# Restrict MySQL access to localhost only
# In my.cnf: bind-address = 127.0.0.1

# Create restricted database user
CREATE USER 'mill'@'localhost' IDENTIFIED BY 'SecurePassword';
GRANT ALL PRIVILEGES ON mill_management.* TO 'mill'@'localhost';
FLUSH PRIVILEGES;

# No remote access
CREATE USER 'mill'@'%' - DO NOT USE
```

### API Security
```
✓ HTTPS only (redirect HTTP to HTTPS)
✓ Strong passwords enforced
✓ Rate limiting enabled
✓ Security headers configured
✓ CORS properly restricted
✓ Input validation on all endpoints
✓ SQL injection prevention (parameterized queries)
✓ XSS protection (no HTML in responses)
```

---

## 📝 Final Deployment Checklist

### Before Going Live
- [ ] Database migrations verified
- [ ] Environment variables configured securely
- [ ] SSL certificate installed
- [ ] Reverse proxy (Nginx) configured
- [ ] Firewall rules set up
- [ ] Backup strategy verified
- [ ] Monitoring/alerting configured
- [ ] Error tracking (Sentry) configured
- [ ] Logs aggregation (CloudWatch/ELK) set up
- [ ] Load balancer configured (if needed)
- [ ] Auto-scaling configured (if needed)
- [ ] Rate limiting tested
- [ ] RBAC tested (register, login, permissions)
- [ ] Database performance verified
- [ ] API load tested (100+ concurrent)
- [ ] Rollback procedure documented
- [ ] Team trained on deployment
- [ ] On-call schedule prepared

### Going Live
- [ ] Deploy to production
- [ ] Monitor for 1 hour (watch logs/metrics)
- [ ] Run health checks
- [ ] Test critical flows
- [ ] Get stakeholder sign-off
- [ ] Document production URLs
- [ ] Update documentation

### After Deployment
- [ ] Monitor for 24 hours
- [ ] Check error rates
- [ ] Verify backups
- [ ] Review logs for warnings
- [ ] Check database performance
- [ ] Gather performance metrics
- [ ] Team retrospective

---

## 🔐 Credentials Management

### Secrets to Configure
```
✓ DATABASE_URL - MySQL connection string
✓ JWT_SECRET - JWT signing key
✓ ADMIN_API_TOKEN - System operations token
✓ WHATSAPP_ACCESS_TOKEN - WhatsApp API token
✓ SSL Certificate - HTTPS certificate
```

### Storage Locations
- Development: `.env` file (Git ignored)
- Production: Environment variables or secret manager
  - AWS Secrets Manager
  - HashiCorp Vault
  - Azure Key Vault
  - Or secure `.env.production` on server (permissions: 600)

### Rotation Schedule
- JWT_SECRET: Every 6 months or if compromised
- ADMIN_API_TOKEN: Every 3 months
- Database password: Every 6 months
- SSL certificate: Before expiration (auto-renew)

---

## 📞 On-Call Support

### Escalation Path
1. Automated alerts → On-call engineer
2. If not responding (5 min) → Page manager
3. If not responding (10 min) → Page director

### Common Issues & Fixes
```
Issue: API not responding
Fix: Check Docker status, restart if needed

Issue: Database connection failed
Fix: Verify MySQL running, check credentials

Issue: High error rate
Fix: Check logs, roll back if needed

Issue: Rate limiting too aggressive
Fix: Adjust limits in rate_limit.go, redeploy

Issue: Memory leak
Fix: Restart service, investigate logs
```

---

## ✅ Deployment Completed

### Verification Commands
```bash
# Health check
curl https://api.production.com/health

# Check uptime
curl https://api.production.com/health | jq '.uptime'

# Monitor logs
docker logs -f mill-api

# Check resource usage
docker stats mill-api

# Verify database connection
curl -H "Authorization: Bearer <token>" \
  https://api.production.com/api/v1/users
```

---

**Status**: ✅ READY FOR PRODUCTION  
**Risk Level**: LOW  
**Recommendation**: PROCEED WITH DEPLOYMENT

---

For questions, refer to:
- API Endpoints: `docs/API.md`
- Architecture: `docs/ARCHITECTURE.md`
- Deployment: `docs/DEPLOYMENT.md`
- Configuration: `docs/CONFIGURATION.md`
