# Authentication & Role-Based Access Control

Complete guide to JWT authentication and role-based access control in the Mill Management System.

## Authentication Overview

The API uses **JWT (JSON Web Tokens)** for stateless authentication. Each user receives a token upon login that proves their identity and contains their role information.

## JWT Token Structure

A JWT consists of three parts separated by dots: `header.payload.signature`

### Header
```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

### Payload (Claims)
```json
{
  "sub": "1",
  "user_id": 1,
  "email": "john@mill.com",
  "name": "John Doe",
  "role": "staff",
  "permissions": ["lunch:own", "payments:own"],
  "exp": 1702814445,
  "iat": 1702728045,
  "iss": "mill-api"
}
```

**Claims Explained**:
| Claim | Description |
|-------|-------------|
| `sub` | Subject (user ID) |
| `user_id` | Numeric user ID |
| `email` | User email address |
| `name` | User full name |
| `role` | User role (admin, manager, staff) |
| `permissions` | Array of permission strings |
| `exp` | Expiration time (Unix timestamp) |
| `iat` | Issued at time (Unix timestamp) |
| `iss` | Issuer (mill-api) |

### Signature
```
HMACSHA256(
  base64UrlEncode(header) + "." +
  base64UrlEncode(payload),
  "your_secret_key"
)
```

The signature ensures the token hasn't been tampered with.

---

## Authentication Flow

```
1. User enters credentials (email + password)
   ↓
2. POST /api/v1/auth/login
   ↓
3. Server validates credentials against database
   ↓
4. If valid:
   - Hash password matches
   - User is active
   ↓
5. Generate JWT token + Refresh token
   ↓
6. Return tokens to client
   ↓
7. Client stores tokens locally
   ↓
8. For subsequent requests:
   - Client includes JWT in Authorization header
   - Server validates token signature
   - Server extracts user info from claims
   - Request proceeds with user context
```

---

## Token Usage

### Include Token in Requests

**Header Format**:
```
Authorization: Bearer <your_jwt_token>
```

**Example cURL**:
```bash
curl -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  http://localhost:8080/api/v1/users/1
```

**Example JavaScript**:
```javascript
const response = await fetch('http://localhost:8080/api/v1/users/1', {
  method: 'GET',
  headers: {
    'Authorization': `Bearer ${token}`,
    'Content-Type': 'application/json'
  }
});
```

---

## Role-Based Access Control (RBAC)

The system uses three roles with hierarchical permissions:

### Admin Role
Full system access. Can:
- Create/update/delete users
- Manage pricing
- View all reports
- Manage payments
- Send WhatsApp notifications
- Configure system

**Permissions**:
```json
[
  "users:create",
  "users:read",
  "users:update",
  "users:delete",
  "pricing:manage",
  "lunch:manage",
  "lunch:read",
  "payments:manage",
  "payments:read",
  "whatsapp:send",
  "admin:*"
]
```

### Manager Role
Supervisory access. Can:
- View team lunch entries
- View team payment status
- View reports for assigned team
- Cannot modify prices or create users

**Permissions**:
```json
[
  "users:read",
  "lunch:read_team",
  "payments:read_team",
  "reports:read_team"
]
```

### Staff Role
Personal access only. Can:
- View own lunch history
- Cancel own lunch entries
- View own payment status

**Permissions**:
```json
[
  "lunch:own",
  "payments:own",
  "users:read_own"
]
```

---

## Permission System

### Permission Format

Permissions follow the format: `resource:action`

**Common Permissions**:
| Permission | Meaning |
|------------|---------|
| `users:create` | Create new users |
| `users:read` | Read all user data |
| `users:read_own` | Read own user data |
| `lunch:own` | Manage own lunch entries |
| `lunch:read` | Read all lunch data |
| `payments:own` | View own payments |
| `payments:manage` | Manage all payments |
| `admin:*` | Admin access to everything |

---

## Authorization Middleware

The system enforces permissions using middleware:

```go
// Pseudocode
func AuthorizeMiddleware(requiredPermissions []string) {
  return func(c *gin.Context) {
    // Extract JWT from Authorization header
    token := c.GetHeader("Authorization")
    
    // Validate token signature
    claims := validateToken(token)
    if !claims.Valid {
      c.JSON(401, ErrorResponse{Message: "Invalid token"})
      c.Abort()
      return
    }
    
    // Check permissions
    for _, required := range requiredPermissions {
      if !hasPermission(claims.Permissions, required) {
        c.JSON(403, ErrorResponse{Message: "Insufficient permissions"})
        c.Abort()
        return
      }
    }
    
    // Add user context to request
    c.Set("user_id", claims.UserID)
    c.Set("role", claims.Role)
    
    c.Next()
  }
}
```

---

## Password Security

### Password Requirements
- Minimum 8 characters
- Must contain uppercase letter
- Must contain lowercase letter
- Must contain number
- Must contain special character

### Password Hashing
- Algorithm: bcrypt
- Cost: 12 (number of rounds)
- Never stored in plain text
- Never returned in API responses

**Example**:
```bash
# Plain password
password = "SecurePass123!"

# Hashed with bcrypt(cost=12)
hash = "$2a$12$R9h7cIPz0gi.URNNR3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jKm2"
```

### Changing Password

**Endpoint**: `PUT /users/:id/password`

**Request**:
```json
{
  "currentPassword": "OldPassword123!",
  "newPassword": "NewPassword456!"
}
```

---

## Token Management

### Access Token
- **Duration**: 24 hours
- **Used for**: API requests
- **Stored**: Client local storage or memory

### Refresh Token
- **Duration**: 7 days
- **Used for**: Getting new access token
- **Stored**: Client secure cookie (httpOnly, secure)

### Token Refresh Flow

```
1. Access token expires
2. Client receives 401 Unauthorized
3. Client uses refresh token to get new access token
4. POST /api/v1/auth/refresh
   {
     "refreshToken": "eyJ..."
   }
5. Server validates refresh token
6. Server returns new access token
7. Client retries original request with new token
```

### Token Invalidation

**Logout Endpoint**: `POST /api/v1/auth/logout`

When a user logs out:
- Refresh token is invalidated server-side
- Access token becomes useless (since it was just generated)
- User cannot use old tokens

---

## Security Best Practices

### For Developers

1. **Environment Variables**
   ```bash
   # Store secrets in .env, never in code
   JWT_SECRET=use_a_strong_random_string_here
   JWT_EXPIRE_HOURS=24
   ```

2. **Generate Strong Secret**
   ```bash
   # Linux/Mac
   openssl rand -base64 32
   
   # Output: 7x9Y2kL8mN3pQ4rS5tU6vW7xY8zA9bC0dE1fG2hI3jK4
   ```

3. **HTTPS in Production**
   - Always use HTTPS to protect tokens in transit
   - Never send JWT over HTTP

4. **Token Expiration**
   - Use short expiration times (24 hours)
   - Use refresh tokens for extended sessions

5. **XSS Prevention**
   - Store tokens in secure, httpOnly cookies when possible
   - Or keep in memory and re-authenticate on page refresh

### For Client Apps

1. **Store Tokens Securely**
   ```javascript
   // ❌ NOT recommended
   localStorage.setItem('token', token) // Vulnerable to XSS
   
   // ✅ Recommended
   // Use httpOnly, secure cookies
   // Or keep in memory (lost on refresh)
   ```

2. **Include Token in Requests**
   ```javascript
   fetch(url, {
     headers: {
       'Authorization': `Bearer ${token}`
     }
   })
   ```

3. **Handle Token Expiration**
   ```javascript
   if (response.status === 401) {
     // Token expired, refresh and retry
     const newToken = await refreshToken()
     // Retry request with new token
   }
   ```

---

## Common Authentication Errors

### 401 Unauthorized: Invalid Token

```json
{
  "error": "INVALID_TOKEN",
  "message": "Token is invalid or expired"
}
```

**Causes**:
- Token is malformed
- Token signature doesn't match
- Token has expired

**Solution**: Login again to get new token

### 401 Unauthorized: Missing Token

```json
{
  "error": "MISSING_TOKEN",
  "message": "Authorization header is missing"
}
```

**Causes**:
- Authorization header not included
- Authorization header is empty

**Solution**: Include Authorization header with token

### 403 Forbidden: Insufficient Permissions

```json
{
  "error": "INSUFFICIENT_PERMISSIONS",
  "message": "Your role does not have permission for this action"
}
```

**Causes**:
- User role doesn't have required permission
- Trying to access admin endpoint as staff

**Solution**: Use appropriate role or contact admin

---

## Role Escalation Prevention

The system prevents privilege escalation through:

1. **Server-side Role Storage**
   - Role is stored in database, not generated by client
   - Client cannot change their own role

2. **Role Verification**
   - Every permission check verifies role in database
   - Token claims are only trusted after signature validation

3. **Admin Actions Restricted**
   - Only admins can create other admins
   - Admin role cannot be self-assigned

---

## Testing Authentication

### Test with Curl

```bash
# 1. Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@mill.com",
    "password": "admin123"
  }'

# Response includes token
# "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# 2. Use token in request
curl -X GET http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Test with Postman

1. Create new request
2. Go to "Authorization" tab
3. Select Type: "Bearer Token"
4. Paste token in Token field
5. Send request

---

## Troubleshooting

### "Token expired" error

```bash
# Solution: Refresh token
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refreshToken": "eyJ..."
  }'
```

### "Invalid password" on login

- Ensure password is correct (case-sensitive)
- Reset password if forgotten

### "User not found" error

- Verify email address is correct
- Check if user is active (not deactivated)

---

**Next**: Learn about [Environment Configuration](./CONFIGURATION.md)
