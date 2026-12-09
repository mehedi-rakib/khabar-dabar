# Database Schema

Complete documentation of all database tables, columns, relationships, and constraints.

## Database Overview

- **Type**: MySQL 8.0+
- **Charset**: utf8mb4 (supports emoji and special characters)
- **Collation**: utf8mb4_unicode_ci
- **Tables**: 6 core + 1 audit table

## Entity Relationship Diagram

```
┌──────────────────┐         ┌──────────────┐
│     users        │─────────│    roles     │
└──────────────────┘         └──────────────┘
    ▲      ▲                       
    │      └─────────────┬─────────┘
    │                    │
    │        ┌───────────┴────────┐
    │        │                    │
┌───┴────────▼──────┐     ┌──────▼─────────┐
│  lunch_entries    │     │    pricing     │
└───────────────────┘     └────────────────┘
    ▲      ▲
    │      │
    │  ┌───┴──────┐     
    │  │          │
┌───┴──▼──────────▼────┐  ┌────────────────────┐
│    payments          │  │ whatsapp_messages  │
└──────────────────────┘  └────────────────────┘
```

---

## Table Definitions

### 1. `users` Table

Stores user information including staff, managers, and admins.

```sql
CREATE TABLE users (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL UNIQUE,
  phone VARCHAR(20) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  role ENUM('admin', 'manager', 'staff') NOT NULL DEFAULT 'staff',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  
  INDEX idx_email (email),
  INDEX idx_role (role),
  INDEX idx_active (active),
  CONSTRAINT chk_phone_format CHECK (phone REGEXP '^[0-9]{10,}$')
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Auto-incrementing primary key |
| name | VARCHAR(255) | User's full name |
| email | VARCHAR(255) | Email (unique, used for login) |
| phone | VARCHAR(20) | Phone number for WhatsApp |
| password_hash | VARCHAR(255) | Bcrypt hashed password (never store plain text) |
| role | ENUM | admin, manager, or staff |
| active | BOOLEAN | Soft delete flag; FALSE = deactivated user |
| created_at | TIMESTAMP | Account creation date |
| updated_at | TIMESTAMP | Last update date |

**Indexes**: email, role, active for faster queries

---

### 2. `roles` Table

Defines available roles and their permissions.

```sql
CREATE TABLE roles (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(50) NOT NULL UNIQUE,
  permissions JSON NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Primary key |
| name | VARCHAR(50) | Role name: admin, manager, staff |
| permissions | JSON | Array of permission strings |
| created_at | TIMESTAMP | Creation date |
| updated_at | TIMESTAMP | Last update date |

**Sample Permissions JSON**:
```json
{
  "admin": [
    "users:create",
    "users:read",
    "users:update",
    "users:delete",
    "pricing:manage",
    "lunch:manage",
    "payments:manage",
    "whatsapp:send"
  ],
  "manager": [
    "lunch:read",
    "payments:read",
    "users:read"
  ],
  "staff": [
    "lunch:own",
    "payments:own"
  ]
}
```

---

### 3. `lunch_entries` Table

Daily lunch records for each staff member.

```sql
CREATE TABLE lunch_entries (
  id INT AUTO_INCREMENT PRIMARY KEY,
  user_id INT NOT NULL,
  date DATE NOT NULL,
  lunch_taken BOOLEAN NOT NULL DEFAULT TRUE,
  lunch_price DECIMAL(10, 2) NOT NULL,
  cancelled BOOLEAN NOT NULL DEFAULT FALSE,
  cancelled_reason VARCHAR(500),
  cancelled_at TIMESTAMP NULL,
  payment_status ENUM('pending', 'paid', 'waived') NOT NULL DEFAULT 'pending',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  UNIQUE KEY unique_user_date (user_id, date),
  INDEX idx_date (date),
  INDEX idx_user_id (user_id),
  INDEX idx_cancelled (cancelled),
  INDEX idx_payment_status (payment_status)
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Primary key |
| user_id | INT | Reference to users table |
| date | DATE | Date of lunch entry |
| lunch_taken | BOOLEAN | TRUE = staff took lunch |
| lunch_price | DECIMAL | Price at time of entry (snapshot) |
| cancelled | BOOLEAN | TRUE = lunch cancelled |
| cancelled_reason | VARCHAR(500) | Reason for cancellation |
| cancelled_at | TIMESTAMP | When lunch was cancelled |
| payment_status | ENUM | pending, paid, or waived |
| created_at | TIMESTAMP | Entry creation date |
| updated_at | TIMESTAMP | Last update date |

**Constraints**:
- UNIQUE(user_id, date) - Only one lunch entry per user per day
- Foreign key to users table

**Indexes**: user_id, date, cancelled, payment_status for filtering

---

### 4. `pricing` Table

Lunch price configurations with effective dates.

```sql
CREATE TABLE pricing (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  price DECIMAL(10, 2) NOT NULL,
  effective_date DATE NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  set_by_admin_id INT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  
  FOREIGN KEY (set_by_admin_id) REFERENCES users(id) ON DELETE RESTRICT,
  INDEX idx_name (name),
  INDEX idx_effective_date (effective_date),
  INDEX idx_active (active),
  CONSTRAINT chk_price_positive CHECK (price > 0)
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Primary key |
| name | VARCHAR(100) | Pricing name: "staff_lunch", "guest_mill", etc. |
| price | DECIMAL | Price in rupees/currency |
| effective_date | DATE | Date when this price becomes active |
| active | BOOLEAN | TRUE = currently active pricing |
| set_by_admin_id | INT | Admin who set this price |
| created_at | TIMESTAMP | Creation date |
| updated_at | TIMESTAMP | Last update date |

**Sample Data**:
```
name: "staff_lunch", price: 100.00, effective_date: 2026-01-01
name: "guest_mill", price: 150.00, effective_date: 2026-01-01
```

---

### 5. `payments` Table

Monthly billing records for each staff member.

```sql
CREATE TABLE payments (
  id INT AUTO_INCREMENT PRIMARY KEY,
  user_id INT NOT NULL,
  month_year VARCHAR(7) NOT NULL,
  total_amount DECIMAL(12, 2) NOT NULL,
  paid_amount DECIMAL(12, 2) NOT NULL DEFAULT 0,
  status ENUM('pending', 'partial', 'paid') NOT NULL DEFAULT 'pending',
  payment_method ENUM('cash', 'transfer', 'check', 'pending') NOT NULL DEFAULT 'pending',
  payment_date TIMESTAMP NULL,
  notes TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  UNIQUE KEY unique_user_month (user_id, month_year),
  INDEX idx_month_year (month_year),
  INDEX idx_status (status),
  INDEX idx_payment_date (payment_date),
  CONSTRAINT chk_amounts CHECK (paid_amount <= total_amount)
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Primary key |
| user_id | INT | Reference to users table |
| month_year | VARCHAR(7) | Format: "2026-12" for December 2026 |
| total_amount | DECIMAL | Total due for the month |
| paid_amount | DECIMAL | Amount already paid |
| status | ENUM | pending, partial, or paid |
| payment_method | ENUM | How payment will be/was made |
| payment_date | TIMESTAMP | Date payment was received |
| notes | TEXT | Additional notes (e.g., cheque number) |
| created_at | TIMESTAMP | Record creation date |
| updated_at | TIMESTAMP | Last update date |

**Constraints**:
- UNIQUE(user_id, month_year) - Only one billing record per user per month
- paid_amount <= total_amount

---

### 6. `whatsapp_messages` Table

Audit trail for WhatsApp notifications.

```sql
CREATE TABLE whatsapp_messages (
  id INT AUTO_INCREMENT PRIMARY KEY,
  user_id INT NOT NULL,
  phone_number VARCHAR(20) NOT NULL,
  message_type ENUM('lunch_cancel', 'payment_reminder', 'other') NOT NULL,
  content TEXT NOT NULL,
  status ENUM('queued', 'sent', 'failed') NOT NULL DEFAULT 'queued',
  retry_count INT NOT NULL DEFAULT 0,
  retry_at TIMESTAMP NULL,
  sent_at TIMESTAMP NULL,
  error_message VARCHAR(500),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  INDEX idx_status (status),
  INDEX idx_message_type (message_type),
  INDEX idx_created_at (created_at),
  INDEX idx_retry_at (retry_at)
);
```

**Columns**:
| Column | Type | Notes |
|--------|------|-------|
| id | INT | Primary key |
| user_id | INT | Reference to users table |
| phone_number | VARCHAR(20) | Recipient phone number |
| message_type | ENUM | Type of message sent |
| content | TEXT | Message content |
| status | ENUM | queued, sent, or failed |
| retry_count | INT | Number of retry attempts |
| retry_at | TIMESTAMP | When to retry if failed |
| sent_at | TIMESTAMP | When message was successfully sent |
| error_message | VARCHAR(500) | Error details if failed |
| created_at | TIMESTAMP | Message creation date |
| updated_at | TIMESTAMP | Last update date |

---

## Common Queries

### Get Current Lunch Price
```sql
SELECT price FROM pricing 
WHERE name = 'staff_lunch' 
AND effective_date <= CURDATE() 
AND active = TRUE 
ORDER BY effective_date DESC 
LIMIT 1;
```

### Get Monthly Lunch Count for User
```sql
SELECT COUNT(*) as lunch_count
FROM lunch_entries
WHERE user_id = ? 
AND MONTH(date) = MONTH(CURDATE())
AND YEAR(date) = YEAR(CURDATE())
AND cancelled = FALSE;
```

### Get Users with Pending Payments
```sql
SELECT u.id, u.name, u.email, p.total_amount
FROM users u
JOIN payments p ON u.id = p.user_id
WHERE p.status IN ('pending', 'partial')
AND p.month_year = DATE_FORMAT(CURDATE(), '%Y-%m');
```

### Get WhatsApp Failed Messages (Retry)
```sql
SELECT * FROM whatsapp_messages
WHERE status = 'failed'
AND retry_count < 3
AND (retry_at IS NULL OR retry_at <= NOW());
```

---

## Migration Strategy

Migrations are version-controlled SQL files in the `migrations/` folder:

1. **001_init_schema.sql** - Create all tables
2. **002_add_indexes.sql** - Performance indexes
3. **003_seed_data.sql** - Default roles and admin user

Run migrations with:
```bash
go run cmd/server/main.go migrate
```

---

## Backup & Recovery

### Regular Backups
```bash
# Backup entire database
mysqldump -u root -p mill_management > backup_$(date +%Y%m%d).sql

# Restore from backup
mysql -u root -p mill_management < backup_20261209.sql
```

### Point-in-Time Recovery
Enable binary logging in MySQL configuration:
```ini
[mysqld]
log-bin=mysql-bin
binlog-format=row
```

---

## Performance Optimization

### Recommended Indexes
- users: email, role, active
- lunch_entries: user_id, date, cancelled
- payments: user_id, month_year, status
- whatsapp_messages: status, created_at, retry_at

### Partitioning (for large datasets)
```sql
ALTER TABLE lunch_entries 
PARTITION BY RANGE (YEAR(date) * 100 + MONTH(date)) (
  PARTITION p202601 VALUES LESS THAN (202602),
  PARTITION p202602 VALUES LESS THAN (202603),
  ...
);
```

---

**Next**: Learn about [API Endpoints](./API.md) and how to interact with the database via REST API.
