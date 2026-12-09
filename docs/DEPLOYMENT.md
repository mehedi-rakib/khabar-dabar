# Deployment Guide

Production deployment guide for the Mill Management API.

## Deployment Overview

```
Local Development
       ↓
Git Repository (GitHub)
       ↓
Staging Environment
       ↓
Production Environment
```

## Pre-Deployment Checklist

Before deploying to production:

- [ ] All tests pass: `go test ./...`
- [ ] Code reviewed and approved
- [ ] Environment variables configured securely
- [ ] Database migrations tested
- [ ] SSL certificates ready
- [ ] Backup strategy in place
- [ ] Monitoring configured
- [ ] Rollback plan documented

---

## Build & Docker

### Build Docker Image

```bash
# Build image
docker build -t mill-api:1.0.0 .

# Tag image
docker tag mill-api:1.0.0 your-registry/mill-api:1.0.0

# Push to registry
docker push your-registry/mill-api:1.0.0
```

### Dockerfile Example

```dockerfile
# Multi-stage build for smaller image size

# Stage 1: Build
FROM golang:1.21 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
  -o server cmd/server/main.go

# Stage 2: Runtime
FROM alpine:3.18

RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/server .
COPY .env.example .env

EXPOSE 8080
CMD ["./server"]
```

### Docker Compose

```yaml
version: '3.8'

services:
  api:
    image: mill-api:1.0.0
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: root:root@tcp(mysql:3306)/mill_management
      JWT_SECRET: ${JWT_SECRET}
      WHATSAPP_MODE: ${WHATSAPP_MODE}
    depends_on:
      - mysql
    networks:
      - mill-network

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_PASSWORD}
      MYSQL_DATABASE: mill_management
    volumes:
      - mysql_data:/var/lib/mysql
    networks:
      - mill-network

volumes:
  mysql_data:

networks:
  mill-network:
```

---

## Deployment Strategies

### Strategy 1: EC2 / VPS (AWS, DigitalOcean, Linode)

#### Setup Server

```bash
# SSH into server
ssh -i key.pem ubuntu@your-server-ip

# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

#### Deploy Application

```bash
# Create app directory
mkdir ~/mill-api
cd ~/mill-api

# Copy docker-compose.yml
scp docker-compose.yml ubuntu@your-server-ip:~/mill-api/

# Copy .env
scp .env ubuntu@your-server-ip:~/mill-api/.env

# Start services
docker-compose up -d

# Check logs
docker-compose logs -f api
```

### Strategy 2: Kubernetes (GKE, EKS, AKS)

#### Create Deployment Manifest

```yaml
# File: k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mill-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: mill-api
  template:
    metadata:
      labels:
        app: mill-api
    spec:
      containers:
      - name: api
        image: your-registry/mill-api:1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: mill-secrets
              key: database-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: mill-secrets
              key: jwt-secret
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
```

#### Deploy to Kubernetes

```bash
# Create secrets
kubectl create secret generic mill-secrets \
  --from-literal=database-url="$DATABASE_URL" \
  --from-literal=jwt-secret="$JWT_SECRET"

# Deploy
kubectl apply -f k8s/deployment.yaml

# Check status
kubectl get deployments
kubectl get pods

# View logs
kubectl logs -f deployment/mill-api
```

---

## Database Migration in Production

### Pre-Migration

```bash
# 1. Backup database
mysqldump -u root -p mill_management > backup_$(date +%Y%m%d).sql

# 2. Test migrations on backup
# 3. Schedule maintenance window
```

### During Migration

```bash
# 1. Put API in maintenance mode (if needed)
# 2. Stop old version
docker-compose stop api

# 3. Run migrations
docker-compose exec mysql mysql -u root -p mill_management < migrations/004_new_schema.sql

# 4. Start new version
docker-compose up -d api

# 5. Verify health
curl http://localhost:8080/health
```

### Post-Migration

```bash
# Verify data integrity
# Check application logs for errors
# Monitor performance
```

---

## SSL/HTTPS Configuration

### Generate SSL Certificate

```bash
# Using Let's Encrypt (Free)
certbot certonly --standalone -d api.mill.com

# Certificates saved to:
# /etc/letsencrypt/live/api.mill.com/
```

### Nginx Reverse Proxy

```nginx
# File: /etc/nginx/sites-enabled/mill-api

server {
    listen 80;
    server_name api.mill.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl;
    server_name api.mill.com;

    ssl_certificate /etc/letsencrypt/live/api.mill.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.mill.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Restart Nginx:
```bash
sudo systemctl restart nginx
```

---

## Environment Configuration

### Production .env

```env
# Database (Use managed database service)
DATABASE_URL=admin:SecurePassword123@prod-mysql.xxxxx.rds.amazonaws.com:3306/mill_management
DB_MAX_OPEN_CONNS=50
DB_MAX_IDLE_CONNS=10

# JWT (Change to strong value)
JWT_SECRET=$(openssl rand -base64 32)
JWT_EXPIRE_HOURS=4

# Server
PORT=8080
ENV=production
LOG_LEVEL=info
REQUEST_TIMEOUT_SECONDS=10
CORS_ALLOWED_ORIGINS=https://app.mill.com,https://admin.mill.com

# WhatsApp (Real mode)
WHATSAPP_MODE=real
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id
WHATSAPP_ACCESS_TOKEN=your_token

# Admin
ADMIN_API_TOKEN=$(openssl rand -base64 32)
```

---

## Monitoring & Logging

### Application Monitoring

```bash
# Monitor container resources
docker stats

# View application logs
docker-compose logs -f api

# Forward logs to ELK Stack or CloudWatch
```

### Health Checks

```bash
# Check API health
curl https://api.mill.com/health

# Check database connection
curl -H "Authorization: Bearer $TOKEN" \
  https://api.mill.com/api/v1/users
```

### Alerts

Setup alerts for:
- API response time > 1s
- Error rate > 1%
- Database connection failures
- Disk space < 10%
- Memory usage > 80%

---

## Backup & Disaster Recovery

### Regular Backups

```bash
# Daily backup script
#!/bin/bash
DATE=$(date +%Y%m%d)
mysqldump -u root -p$DB_PASSWORD mill_management | \
  gzip > /backups/mill_management_$DATE.sql.gz
```

### Backup Storage

- Primary: Local backup drive
- Secondary: AWS S3 / Google Cloud Storage
- Retention: 30 days

### Disaster Recovery

```bash
# Restore from backup
gunzip < /backups/mill_management_20261209.sql.gz | \
  mysql -u root -p mill_management
```

---

## Scaling

### Horizontal Scaling

**Multiple API instances**:
```bash
# Start 3 instances behind load balancer
docker-compose up -d --scale api=3
```

**Load Balancer** (Nginx, HAProxy):
```nginx
upstream mill_api {
  server api1:8080;
  server api2:8080;
  server api3:8080;
}

server {
  listen 80;
  location / {
    proxy_pass http://mill_api;
  }
}
```

### Vertical Scaling

**Increase server resources**:
- More CPU cores
- More RAM
- Faster SSD storage

---

## Rollback Plan

### If Issues Occur

```bash
# 1. Check logs
docker-compose logs api

# 2. Revert to previous version
docker-compose down
docker pull your-registry/mill-api:previous-version
docker-compose up -d

# 3. Restore database if needed
gunzip < backup.sql.gz | mysql -u root -p mill_management

# 4. Verify health
curl https://api.mill.com/health
```

---

## Security Hardening

### Network Security

- [ ] Enable SSL/HTTPS
- [ ] Configure firewall
  ```bash
  sudo ufw allow 80/tcp
  sudo ufw allow 443/tcp
  sudo ufw enable
  ```
- [ ] Disable SSH password auth
- [ ] Enable 2FA

### Application Security

- [ ] Rotate secrets regularly
- [ ] Enable API rate limiting
- [ ] Implement DDoS protection
- [ ] Regular security audits

### Database Security

- [ ] Enable encryption at rest
- [ ] Enable encryption in transit
- [ ] Regular backups
- [ ] Access control / VPC

---

## Performance Tuning

### Database Optimization

```bash
# Add indexes
CREATE INDEX idx_user_email ON users(email);
CREATE INDEX idx_lunch_date ON lunch_entries(date);
CREATE INDEX idx_payment_month ON payments(month_year);
```

### Cache Configuration

```go
// Add Redis caching for frequently accessed data
cache := redis.NewClient(&redis.Options{
  Addr: "localhost:6379",
})
```

### Connection Pooling

```env
DB_MAX_OPEN_CONNS=100
DB_MAX_IDLE_CONNS=10
```

---

## Troubleshooting

### API not responding

```bash
# Check if container is running
docker ps | grep mill-api

# Check logs
docker logs mill-api

# Restart container
docker-compose restart api
```

### Database connection errors

```bash
# Check MySQL is running
docker ps | grep mysql

# Check credentials
docker exec mill-api cat /app/.env | grep DATABASE_URL

# Test connection
docker exec mysql mysql -u root -p -e "SELECT 1"
```

### High response times

```bash
# Check database performance
docker exec mysql mysql -u root -p -e "SHOW PROCESSLIST"

# Check server resources
docker stats

# Add caching or optimize queries
```

---

## Maintenance Windows

### Scheduled Maintenance

```
Weekly: Every Sunday 2 AM - 3 AM UTC
- Database optimization
- Backup verification
- Security patches
```

### Emergency Maintenance

For critical issues:
1. Post notice to users
2. Stop API gracefully
3. Fix issue
4. Restart
5. Monitor closely

---

**Deployment Complete!** Monitor production and address any issues immediately.

For issues, refer to [Troubleshooting](./TROUBLESHOOTING.md) or [Development Guide](./DEVELOPMENT.md).
