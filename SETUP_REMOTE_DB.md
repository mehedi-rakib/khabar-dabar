# Backend Setup with Remote Database

**Database**: mydb.mehedirakib.com/khabar_dabar  
**Status**: Ready for deployment

---

## 🚀 STEP 1: Get Your MySQL Credentials

Go to: https://mydb.mehedirakib.com

1. Find your MySQL username (usually `root` or your custom user)
2. Get your MySQL password
3. Database name: `khabar_dabar`

---

## 🚀 STEP 2: Setup .env File on Your VPS

### Option A: Use Provided .env.production

```bash
# Navigate to project
cd /path/to/khabar-dabar

# Copy production env file
cp .env.production .env

# Edit with your credentials
nano .env
```

### Option B: Create .env Manually

```bash
nano .env
```

**Paste this (replace YOUR values):**

```env
DATABASE_URL=your_mysql_user:your_mysql_password@tcp(mydb.mehedirakib.com:3306)/khabar_dabar
DB_LOG_LEVEL=warn
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100

JWT_SECRET=generate_strong_string_with_openssl_rand
JWT_EXPIRE_HOURS=4
JWT_REFRESH_EXPIRE_DAYS=7

PORT=8080
ENV=production
LOG_LEVEL=warn
CORS_ALLOWED_ORIGINS=https://your-domain.com,*
REQUEST_TIMEOUT_SECONDS=10

WHATSAPP_MODE=mock
ADMIN_API_TOKEN=generate_strong_string_with_openssl_rand
```

---

## 🚀 STEP 3: Generate Strong Secrets

```bash
# Generate JWT_SECRET
openssl rand -base64 32

# Generate ADMIN_API_TOKEN
openssl rand -base64 32

# Copy these values into your .env file
```

---

## 🚀 STEP 4: Test Database Connection

```bash
# From your VPS, test connection to remote MySQL
mysql -h mydb.mehedirakib.com -u your_mysql_user -p -D khabar_dabar -e "SHOW TABLES;"

# Enter password when prompted
```

**Expected output:**
```
+----------------------------+
| Tables_in_khabar_dabar     |
+----------------------------+
| users                      |
| lunch_entries              |
| pricing                    |
| payments                   |
| whatsapp_messages          |
+----------------------------+
```

---

## 🚀 STEP 5: Check Go Installation

```bash
# Check Go version
go version

# Should show: go version go1.21.x ...
```

If not installed:
```bash
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

---

## 🚀 STEP 6: Download Dependencies

```bash
cd /path/to/khabar-dabar

# Download all Go dependencies
go mod download

# Tidy up
go mod tidy

# Verify
ls -la go.sum
```

---

## 🚀 STEP 7: Build the Backend

```bash
cd /path/to/khabar-dabar

# Build binary
go build -o bin/server cmd/server/main.go

# Verify build successful
ls -lh bin/server
```

---

## 🚀 STEP 8: Test Run the Backend

```bash
# Run the server (test)
./bin/server

# Expected output:
# Starting Mill Management API...
# Database connected successfully
# Running database migrations...
# Server listening on :8080
```

**Stop with:** `Ctrl + C`

---

## 🚀 STEP 9: Health Check

**In another terminal:**

```bash
# Test health endpoint
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","version":"1.0.0","database":"connected","uptime":X}
```

---

## 🚀 STEP 10: Create First Admin User

```bash
# Register admin user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin User",
    "email": "admin@mill.com",
    "phone": "9876543210",
    "password": "Admin@123",
    "role": "admin"
  }'

# Expected: 201 Created with user data
```

---

## 🚀 STEP 11: Test Login

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "Admin@123"
  }'

# Save the token from response:
# {"success":true,"data":{"token":"eyJ...","user":{...}}}
```

---

## 🚀 STEP 12: Run Backend in Background (Production)

### Option A: Using nohup (Simple)

```bash
cd /path/to/khabar-dabar

# Run in background
nohup ./bin/server > api.log 2>&1 &

# Check it's running
ps aux | grep server

# View logs
tail -f api.log
```

### Option B: Using Systemd Service (Recommended)

**Create service file:**
```bash
sudo nano /etc/systemd/system/mill-api.service
```

**Paste this (replace paths):**
```ini
[Unit]
Description=Mill Management API
After=network.target

[Service]
Type=simple
User=your_username
WorkingDirectory=/path/to/khabar-dabar
Environment="PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin"
ExecStart=/path/to/khabar-dabar/bin/server
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=multi-user.target
```

**Enable and start:**
```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable (auto-start on reboot)
sudo systemctl enable mill-api

# Start service
sudo systemctl start mill-api

# Check status
sudo systemctl status mill-api

# View logs
sudo journalctl -u mill-api -f
```

**Stop service:**
```bash
sudo systemctl stop mill-api
```

**Restart service:**
```bash
sudo systemctl restart mill-api
```

---

## 🚀 STEP 13: Setup Nginx Reverse Proxy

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

**Paste this:**
```nginx
server {
    listen 80;
    server_name your-domain.com api.your-domain.com;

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

**Enable Nginx config:**
```bash
sudo ln -s /etc/nginx/sites-available/mill-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

---

## 🚀 STEP 14: Setup SSL (HTTPS)

```bash
# Install Certbot
sudo apt install certbot python3-certbot-nginx -y

# Get certificate
sudo certbot certonly --standalone -d your-domain.com -d api.your-domain.com

# Update Nginx with SSL
sudo nano /etc/nginx/sites-available/mill-api
```

**Updated Nginx config:**
```nginx
# HTTP redirect to HTTPS
server {
    listen 80;
    server_name your-domain.com api.your-domain.com;
    return 301 https://$server_name$request_uri;
}

# HTTPS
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
    }
}
```

**Restart Nginx:**
```bash
sudo nginx -t
sudo systemctl restart nginx
```

---

## 🚀 STEP 15: Firewall Setup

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
```

---

## 📋 QUICK COMMAND SEQUENCE (Copy & Paste)

```bash
# 1. Navigate to project
cd /path/to/khabar-dabar

# 2. Setup environment
cp .env.production .env
# Edit .env with your database credentials

# 3. Test database connection
mysql -h mydb.mehedirakib.com -u your_mysql_user -p -D khabar_dabar -e "SHOW TABLES;"

# 4. Download dependencies
go mod download && go mod tidy

# 5. Build binary
go build -o bin/server cmd/server/main.go

# 6. Test run (press Ctrl+C to stop)
./bin/server

# 7. Run in background (if test successful)
nohup ./bin/server > api.log 2>&1 &

# 8. Verify running
ps aux | grep server
curl http://localhost:8080/health

# 9. View logs
tail -f api.log
```

---

## ✅ PRODUCTION CHECKLIST

- [ ] .env file created with correct DATABASE_URL
- [ ] Database connection verified (mysql test command works)
- [ ] Go dependencies downloaded
- [ ] Binary built successfully
- [ ] Test run successful
- [ ] Health check passing (curl http://localhost:8080/health)
- [ ] Admin user created
- [ ] Login endpoint working
- [ ] Backend running in background
- [ ] Nginx configured as reverse proxy
- [ ] SSL certificate installed
- [ ] Firewall rules configured

---

## 🔍 TROUBLESHOOTING

### Database Connection Error

```bash
# Test connection
mysql -h mydb.mehedirakib.com -u your_user -p -D khabar_dabar -e "SELECT 1;"

# If fails, check:
# 1. Username is correct
# 2. Password is correct
# 3. Database name is correct (khabar_dabar)
# 4. Remote MySQL allows external connections
```

### Port 8080 Already in Use

```bash
# Find what's using port 8080
sudo lsof -i :8080

# Kill it (if needed)
sudo kill -9 <PID>

# Or change PORT in .env
```

### Backend won't start

```bash
# Check logs
tail -f api.log

# Check database
mysql -h mydb.mehedirakib.com -u your_user -p -e "SELECT 1;"

# Check Go binary
./bin/server
```

### Nginx not connecting to backend

```bash
# Test backend is running
curl http://localhost:8080/health

# Check Nginx config
sudo nginx -t

# Check Nginx logs
sudo tail -f /var/log/nginx/error.log
```

---

## 📞 NEXT STEPS

1. **Prepare**: Get MySQL credentials for khabar_dabar
2. **Setup**: Follow the quick command sequence above
3. **Test**: Run all verification commands
4. **Monitor**: Watch logs for errors
5. **Phase 2**: Begin lunch, pricing, payments endpoints

---

**Ready to deploy?** Run the commands and report back! 🚀
