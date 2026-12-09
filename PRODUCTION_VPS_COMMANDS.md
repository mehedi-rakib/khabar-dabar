# Production VPS Deployment Commands

**Status**: Repository pulled to VPS  
**Next Step**: Setup and Deploy

---

## 🚀 STEP 1: Navigate to Project & Setup Environment

```bash
# Navigate to project directory
cd /path/to/khabar-dabar

# Create .env file for production
cp .env.example .env

# Edit environment file with your production values
nano .env
# OR
vi .env
```

### Edit `./.env` - Replace with your values:
```env
# Database (YOUR VPS MYSQL)
DATABASE_URL=root:your_password@tcp(localhost:3306)/mill_management
DB_LOG_LEVEL=warn
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100

# JWT
JWT_SECRET=your_strong_random_secret_here
JWT_EXPIRE_HOURS=4
JWT_REFRESH_EXPIRE_DAYS=7

# Server
PORT=8080
ENV=production
LOG_LEVEL=warn
CORS_ALLOWED_ORIGINS=https://your-domain.com,https://admin.your-domain.com
REQUEST_TIMEOUT_SECONDS=10

# WhatsApp
WHATSAPP_MODE=mock
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id
WHATSAPP_ACCESS_TOKEN=your_token

# Admin Operations
ADMIN_API_TOKEN=your_strong_admin_token_here
```

**Generate strong secrets:**
```bash
# Generate JWT_SECRET
openssl rand -base64 32

# Generate ADMIN_API_TOKEN
openssl rand -base64 32
```

---

## 🚀 STEP 2: Setup MySQL Database

### Option A: If MySQL Already Installed
```bash
# Login to MySQL
mysql -u root -p

# Create database
CREATE DATABASE mill_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# Create user
CREATE USER 'mill'@'localhost' IDENTIFIED BY 'your_secure_password';

# Grant privileges
GRANT ALL PRIVILEGES ON mill_management.* TO 'mill'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### Option B: If Need to Install MySQL
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install mysql-server -y

# Start MySQL
sudo systemctl start mysql
sudo systemctl enable mysql

# Secure MySQL (recommended)
sudo mysql_secure_installation

# Then follow Option A above
```

### Run Database Migrations
```bash
# Navigate to project
cd /path/to/khabar-dabar

# Run migrations
mysql -u root -p mill_management < migrations/001_init_schema.sql

# Verify tables created
mysql -u root -p mill_management -e "SHOW TABLES;"
```

Expected output:
```
+-----------------------------+
| Tables_in_mill_management   |
+-----------------------------+
| users                       |
| lunch_entries               |
| pricing                     |
| payments                    |
| whatsapp_messages           |
+-----------------------------+
```

---

## 🚀 STEP 3: Install Go (If Not Installed)

```bash
# Check if Go installed
go version

# If not, install Go 1.21+
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add to PATH
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify
go version
```

---

## 🚀 STEP 4: Download Go Dependencies

```bash
cd /path/to/khabar-dabar

# Download all dependencies
go mod download

# Tidy up dependencies
go mod tidy

# Verify go.sum created
ls -la go.sum
```

---

## 🚀 STEP 5: Build the Application

```bash
cd /path/to/khabar-dabar

# Build binary
go build -o bin/server cmd/server/main.go

# Verify binary created
ls -la bin/server
./bin/server --version  # May not work, that's okay
```

---

## 🚀 STEP 6: Run the API Server

### Option A: Run Directly
```bash
cd /path/to/khabar-dabar

# Run the server
./bin/server

# Expected output:
# Starting Mill Management API...
# Database connected successfully
# Running database migrations...
# Server listening on :8080
```

### Option B: Run with Go
```bash
cd /path/to/khabar-dabar
go run cmd/server/main.go
```

### Option C: Run in Background (using nohup)
```bash
cd /path/to/khabar-dabar
nohup ./bin/server > api.log 2>&1 &

# Check it's running
ps aux | grep server

# View logs
tail -f api.log
```

### Option D: Run with Systemd (Recommended for Production)

**Create service file:**
```bash
sudo nano /etc/systemd/system/mill-api.service
```

**Add this content:**
```ini
[Unit]
Description=Mill Management API
After=network.target mysql.service
Wants=mysql.service

[Service]
Type=simple
User=your_username
WorkingDirectory=/path/to/khabar-dabar
Environment="PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin"
ExecStart=/path/to/khabar-dabar/bin/server
Restart=on-failure
RestartSec=10s

# Security settings
PrivateTmp=true
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=yes

[Install]
WantedBy=multi-user.target
```

**Enable and start service:**
```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service (auto-start on reboot)
sudo systemctl enable mill-api

# Start service
sudo systemctl start mill-api

# Check status
sudo systemctl status mill-api

# View logs
sudo journalctl -u mill-api -f
```

---

## 🚀 STEP 7: Verify API is Running

```bash
# Health check
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","version":"1.0.0","database":"connected","uptime":X}
```

---

## 🚀 STEP 8: Test Authentication Flow

### Register first admin user:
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

# Expected response:
# {"success":true,"data":{"id":1,"name":"Admin User",...},"timestamp":"..."}
```

### Login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "Admin@123"
  }'

# Save the token:
# {"success":true,"data":{"token":"eyJ...","user":{...}}}
```

### Use token to test protected endpoint:
```bash
# Replace TOKEN with actual token from login
curl -H "Authorization: Bearer TOKEN" \
  http://localhost:8080/api/v1/users

# Expected: 200 OK with user data
```

---

## 🚀 STEP 9: Setup Reverse Proxy (Nginx)

**Install Nginx:**
```bash
sudo apt update
sudo apt install nginx -y
sudo systemctl start nginx
sudo systemctl enable nginx
```

**Configure Nginx:**
```bash
sudo nano /etc/nginx/sites-available/mill-api
```

**Add this configuration:**
```nginx
server {
    listen 80;
    server_name your-domain.com api.your-domain.com;

    # Redirect HTTP to HTTPS (optional, add after SSL)
    # return 301 https://$server_name$request_uri;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
        proxy_connect_timeout 75s;
    }
}
```

**Enable Nginx config:**
```bash
sudo ln -s /etc/nginx/sites-available/mill-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

---

## 🚀 STEP 10: Setup SSL Certificate (HTTPS)

```bash
# Install Certbot
sudo apt install certbot python3-certbot-nginx -y

# Get SSL certificate
sudo certbot certonly --standalone -d your-domain.com -d api.your-domain.com

# Update Nginx config with SSL
sudo nano /etc/nginx/sites-available/mill-api
```

**Add SSL configuration:**
```nginx
server {
    listen 80;
    server_name your-domain.com api.your-domain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name your-domain.com api.your-domain.com;

    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
    }
}
```

**Restart Nginx:**
```bash
sudo nginx -t
sudo systemctl restart nginx
```

---

## 🚀 STEP 11: Setup Auto-Renewal of SSL

```bash
# Test renewal
sudo certbot renew --dry-run

# Enable auto-renewal
sudo systemctl enable certbot.timer
sudo systemctl start certbot.timer

# Check status
sudo systemctl status certbot.timer
```

---

## 🚀 STEP 12: Firewall Setup (UFW)

```bash
# Enable firewall
sudo ufw enable

# Allow SSH
sudo ufw allow 22/tcp

# Allow HTTP
sudo ufw allow 80/tcp

# Allow HTTPS
sudo ufw allow 443/tcp

# Check status
sudo ufw status

# Output should show:
# Status: active
# 22/tcp    ALLOW
# 80/tcp    ALLOW
# 443/tcp   ALLOW
```

---

## 🚀 STEP 13: Backup Database

```bash
# Daily backup script
sudo nano /usr/local/bin/backup-mill-db.sh
```

**Add this:**
```bash
#!/bin/bash
BACKUP_DIR="/var/backups/mill-db"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
mkdir -p $BACKUP_DIR

mysqldump -u root -p$MYSQL_PASSWORD mill_management | gzip > $BACKUP_DIR/mill_$TIMESTAMP.sql.gz

# Keep only last 30 days
find $BACKUP_DIR -type f -mtime +30 -delete
```

**Make executable:**
```bash
sudo chmod +x /usr/local/bin/backup-mill-db.sh

# Add to cron (daily at 2 AM)
sudo crontab -e

# Add line:
# 0 2 * * * /usr/local/bin/backup-mill-db.sh
```

---

## 🚀 STEP 14: Monitor Logs

```bash
# Real-time logs (if using systemd)
sudo journalctl -u mill-api -f

# Or if using nohup
tail -f /path/to/khabar-dabar/api.log

# Check for errors
grep ERROR api.log
grep WARN api.log
```

---

## 📋 QUICK COMMAND SUMMARY

```bash
# 1. Setup environment
cp .env.example .env
# Edit .env with your values

# 2. Database setup
mysql -u root -p mill_management < migrations/001_init_schema.sql

# 3. Build
go build -o bin/server cmd/server/main.go

# 4. Run (option: systemd service)
sudo systemctl start mill-api

# 5. Verify
curl http://localhost:8080/health

# 6. Test auth
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@mill.com","password":"Admin@123"}'

# 7. View logs
sudo journalctl -u mill-api -f
```

---

## ✅ DEPLOYMENT CHECKLIST

- [ ] `.env` configured with production values
- [ ] Database created and migrations run
- [ ] Go dependencies downloaded
- [ ] Binary built successfully
- [ ] API running (systemd service active)
- [ ] Health check passing
- [ ] Auth endpoints working
- [ ] Admin user created
- [ ] Nginx configured as reverse proxy
- [ ] SSL certificate installed
- [ ] Firewall rules configured
- [ ] Backup script scheduled
- [ ] Logs monitored

---

## 🔍 TROUBLESHOOTING

### Port 8080 already in use
```bash
# Find process using port
sudo lsof -i :8080

# Kill process (if needed)
sudo kill -9 <PID>

# Or change PORT in .env
```

### Database connection failed
```bash
# Test MySQL connection
mysql -u root -p -h localhost -e "SELECT 1;"

# Check MySQL running
sudo systemctl status mysql

# View MySQL logs
sudo tail -f /var/log/mysql/error.log
```

### Permission denied when running
```bash
# Make binary executable
chmod +x bin/server

# Check permissions
ls -la bin/server
```

### Systemd service won't start
```bash
# Check service status
sudo systemctl status mill-api

# View service logs
sudo journalctl -u mill-api -n 50

# Restart service
sudo systemctl restart mill-api
```

---

## 📞 NEXT STEPS

1. ✅ Run these commands step by step
2. ✅ Verify API is running: `curl http://localhost:8080/health`
3. ✅ Create admin user via auth endpoints
4. ✅ Test full auth flow
5. ✅ Monitor logs for errors
6. ✅ Begin Phase 2 development

---

**Ready to run these commands?** 🚀

Execute them one by one and let me know if you hit any issues!
