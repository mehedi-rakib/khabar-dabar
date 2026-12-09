# Backend Setup for bk.thundertechbd.com

**Domain**: bk.thundertechbd.com  
**Backend**: Running on localhost:8080 (same server)  
**Database**: MySQL on localhost:3306  

---

## 🚀 QUICK START - COPY & PASTE COMMANDS

### **1️⃣ Setup Environment File**

```bash
cd /path/to/khabar-dabar

# Copy production env
cp .env.production .env

# Edit with your MySQL password
nano .env
```

**Replace in .env:**
```
DATABASE_URL=root:YOUR_MYSQL_PASSWORD@tcp(localhost:3306)/khabar_dabar
JWT_SECRET=GENERATE_WITH_openssl_rand_-base64_32
ADMIN_API_TOKEN=GENERATE_WITH_openssl_rand_-base64_32
```

### **2️⃣ Generate Secrets**

```bash
# Copy the output and paste into .env
openssl rand -base64 32
```

Do this twice - once for `JWT_SECRET` and once for `ADMIN_API_TOKEN`

### **3️⃣ Test Database Connection**

```bash
# Test connection to localhost MySQL
mysql -u root -p -D khabar_dabar -e "SHOW TABLES;"

# Enter your MySQL password when prompted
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

### **4️⃣ Build Backend**

```bash
cd /path/to/khabar-dabar

# Download dependencies
go mod download && go mod tidy

# Build binary
go build -o bin/server cmd/server/main.go

# Verify
ls -lh bin/server
```

### **5️⃣ Test Run Backend**

```bash
./bin/server

# Expected output:
# Starting Mill Management API...
# Database connected successfully
# Running database migrations...
# Server listening on :8080
```

**Stop with:** `Ctrl + C`

### **6️⃣ Verify Health Check**

**In another terminal:**

```bash
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","version":"1.0.0","database":"connected","uptime":X}
```

### **7️⃣ Create Admin User**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin",
    "email": "admin@mill.com",
    "phone": "9876543210",
    "password": "Admin@123",
    "role": "admin"
  }'
```

### **8️⃣ Run Backend in Background**

```bash
# Run with nohup
nohup ./bin/server > api.log 2>&1 &

# Verify running
ps aux | grep server

# View logs
tail -f api.log
```

---

## 🌐 STEP 9: Configure Nginx for bk.thundertechbd.com

### **Install Nginx**

```bash
sudo apt update
sudo apt install nginx -y
sudo systemctl start nginx
sudo systemctl enable nginx
```

### **Create Nginx Config**

```bash
sudo nano /etc/nginx/sites-available/mill-api
```

**Paste this config:**

```nginx
upstream mill_api {
    server localhost:8080;
}

# HTTP - Redirect to HTTPS
server {
    listen 80;
    server_name bk.thundertechbd.com www.bk.thundertechbd.com;
    return 301 https://$server_name$request_uri;
}

# HTTPS
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name bk.thundertechbd.com www.bk.thundertechbd.com;

    # SSL Certificates (add after getting Let's Encrypt cert)
    # ssl_certificate /etc/letsencrypt/live/bk.thundertechbd.com/fullchain.pem;
    # ssl_certificate_key /etc/letsencrypt/live/bk.thundertechbd.com/privkey.pem;

    # Proxy to backend
    location / {
        proxy_pass http://mill_api;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
        proxy_connect_timeout 75s;
        
        # Websocket support (if needed later)
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }

    # Health check endpoint
    location /health {
        proxy_pass http://mill_api;
        access_log off;
    }
}
```

### **Enable Nginx Config**

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/mill-api /etc/nginx/sites-enabled/

# Test config
sudo nginx -t

# Reload Nginx
sudo systemctl restart nginx
```

### **Verify Nginx is Working**

```bash
curl -H "Host: bk.thundertechbd.com" http://localhost
# Should show backend response or proxy it
```

---

## 🔒 STEP 10: Setup SSL Certificate (HTTPS)

### **Install Certbot**

```bash
sudo apt install certbot python3-certbot-nginx -y
```

### **Get SSL Certificate**

```bash
# Get certificate for your domain
sudo certbot certonly --standalone -d bk.thundertechbd.com -d www.bk.thundertechbd.com

# When prompted:
# 1. Enter your email
# 2. Agree to terms
# 3. Choose No for EFF emails
```

### **Update Nginx Config with SSL**

```bash
sudo nano /etc/nginx/sites-available/mill-api
```

**Uncomment the SSL lines:**

```nginx
ssl_certificate /etc/letsencrypt/live/bk.thundertechbd.com/fullchain.pem;
ssl_certificate_key /etc/letsencrypt/live/bk.thundertechbd.com/privkey.pem;
```

**Reload Nginx:**

```bash
sudo nginx -t
sudo systemctl restart nginx
```

### **Test HTTPS**

```bash
curl https://bk.thundertechbd.com/health
```

### **Auto-Renew SSL**

```bash
# Enable auto-renewal
sudo systemctl enable certbot.timer
sudo systemctl start certbot.timer

# Test renewal
sudo certbot renew --dry-run
```

---

## 🔥 STEP 11: Firewall Setup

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

## 📊 STEP 12: Setup Systemd Service (Auto-start)

**Create service file:**

```bash
sudo nano /etc/systemd/system/mill-api.service
```

**Paste this:**

```ini
[Unit]
Description=Mill Management API
After=network.target mysql.service

[Service]
Type=simple
User=your_username
WorkingDirectory=/path/to/khabar-dabar
Environment="PATH=/usr/local/go/bin:/usr/local/bin:/usr/bin"
ExecStart=/path/to/khabar-dabar/bin/server
Restart=on-failure
RestartSec=10s

# Security
PrivateTmp=true
NoNewPrivileges=true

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

---

## 📋 YOUR .env FILE (LOCALHOST)

```env
################################
# bk.thundertechbd.com
################################

DATABASE_URL=root:YOUR_PASSWORD@tcp(localhost:3306)/khabar_dabar
DB_LOG_LEVEL=warn
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100

JWT_SECRET=YOUR_SECRET_FROM_openssl_rand
JWT_EXPIRE_HOURS=4
JWT_REFRESH_EXPIRE_DAYS=7

PORT=8080
ENV=production
LOG_LEVEL=warn
CORS_ALLOWED_ORIGINS=https://bk.thundertechbd.com,http://localhost:3000
REQUEST_TIMEOUT_SECONDS=10

WHATSAPP_MODE=mock
ADMIN_API_TOKEN=YOUR_TOKEN_FROM_openssl_rand
```

---

## 🧪 TESTING AFTER DEPLOYMENT

### **Test API is Running**

```bash
# Local
curl http://localhost:8080/health

# Via domain (after Nginx setup)
curl https://bk.thundertechbd.com/health
```

### **Register Admin User**

```bash
curl -X POST https://bk.thundertechbd.com/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin",
    "email": "admin@mill.com",
    "phone": "9876543210",
    "password": "Admin@123",
    "role": "admin"
  }'
```

### **Login**

```bash
curl -X POST https://bk.thundertechbd.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "Admin@123"
  }'
```

### **Monitor Logs**

```bash
# If using systemd
sudo journalctl -u mill-api -f

# If using nohup
tail -f /path/to/khabar-dabar/api.log
```

---

## ✅ COMPLETE DEPLOYMENT CHECKLIST

- [ ] .env configured with MySQL password
- [ ] Database connection test successful
- [ ] Go dependencies downloaded
- [ ] Binary built successfully
- [ ] Test run shows "Server listening on :8080"
- [ ] Health check works: `curl http://localhost:8080/health`
- [ ] Admin user created successfully
- [ ] Backend running in background (systemd or nohup)
- [ ] Nginx installed and config created
- [ ] SSL certificate obtained from Let's Encrypt
- [ ] HTTPS working: `curl https://bk.thundertechbd.com/health`
- [ ] Firewall rules configured
- [ ] Auto-renewal scheduled for SSL

---

## 🔍 TROUBLESHOOTING

### Database Connection Failed

```bash
# Test MySQL connection
mysql -u root -p -e "SELECT 1;"

# Check MySQL running
sudo systemctl status mysql

# If not running
sudo systemctl start mysql
sudo systemctl enable mysql
```

### Backend won't start

```bash
# Check logs
./bin/server

# If nohup - check logs
tail -f api.log

# Check port
sudo lsof -i :8080
```

### Nginx not connecting

```bash
# Test backend is running
curl http://localhost:8080/health

# Test Nginx config
sudo nginx -t

# Restart Nginx
sudo systemctl restart nginx

# Check Nginx logs
sudo tail -f /var/log/nginx/error.log
```

### SSL Certificate Issues

```bash
# Check certificate
sudo certbot certificates

# Renew manually
sudo certbot renew --force-renewal

# Fix permissions
sudo chmod -R 755 /etc/letsencrypt/live/
```

---

## 📞 NEXT STEPS

1. ✅ Update `.env` with your MySQL password
2. ✅ Run the quick start commands
3. ✅ Verify health check works
4. ✅ Setup Nginx reverse proxy
5. ✅ Get SSL certificate
6. ✅ Test HTTPS access
7. ✅ Begin Phase 2 development

---

## 🎯 ACCESS YOUR API

**After deployment:**

```
✅ Local: http://localhost:8080
✅ Via Domain: https://bk.thundertechbd.com
✅ Health: https://bk.thundertechbd.com/health
✅ Login: https://bk.thundertechbd.com/api/v1/auth/login
```

---

**Ready to deploy?** Run the commands and report back! 🚀
