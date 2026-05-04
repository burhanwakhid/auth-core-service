# Auth Core Service - API Documentation

Base URL: `http://localhost:8080/api/v1`

## Table of Contents

- [Authentication](#authentication)
  - [Register](#register)
  - [Login](#login)
  - [Refresh Token](#refresh-token)
  - [Logout](#logout)
- [Email Verification](#email-verification)
  - [Verify Email](#verify-email)
  - [Resend Verification](#resend-verification)
- [Password Management](#password-management)
  - [Forgot Password](#forgot-password)
  - [Reset Password](#reset-password)
  - [Change Password](#change-password)
- [User](#user)
  - [Get Current User](#get-current-user)
- [Sessions](#sessions)
  - [List Sessions](#list-sessions)
  - [Revoke Session](#revoke-session)
  - [Revoke All Sessions](#revoke-all-sessions)
- [Error Codes](#error-codes)

---

## Authentication

### Register

Create a new user account.

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123",
  "full_name": "John Doe"
}
```

**Validation Rules:**
- `email`: Required, valid email format, max 255 characters
- `password`: Required, min 8 characters, must contain letters and numbers
- `full_name`: Required, min 2 characters, max 100 characters

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Registration successful",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "email_verified": false,
      "roles": ["user"],
      "created_at": "2025-01-20T10:30:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4...",
    "expires_at": "2025-01-20T10:45:00Z"
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid input data |
| 409 | `EMAIL_EXISTS` | Email already registered |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Login

Authenticate a user and receive tokens.

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123",
  "device_info": "Chrome on macOS",
  "ip_address": "192.168.1.1"
}
```

**Validation Rules:**
- `email`: Required, valid email format
- `password`: Required
- `device_info`: Optional, max 255 characters
- `ip_address`: Optional, valid IP address

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "email_verified": true,
      "roles": ["user"],
      "created_at": "2025-01-20T10:30:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4...",
    "expires_at": "2025-01-20T10:45:00Z"
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid input data |
| 401 | `INVALID_CREDENTIALS` | Wrong email or password |
| 403 | `ACCOUNT_LOCKED` | Account temporarily locked |
| 403 | `ACCOUNT_INACTIVE` | Account is deactivated |
| 429 | `RATE_LIMITED` | Too many login attempts |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Refresh Token

Get a new access token using a refresh token.

**Endpoint:** `POST /auth/refresh`

**Request Body:**
```json
{
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4..."
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Token refreshed",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "bmV3IHJlZnJlc2ggdG9rZW4...",
    "expires_at": "2025-01-20T11:00:00Z"
  }
}
```

**Note:** Refresh token rotation is enabled. Each refresh request returns a new refresh token and invalidates the old one.

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Missing refresh token |
| 401 | `INVALID_TOKEN` | Invalid or expired refresh token |
| 401 | `TOKEN_REVOKED` | Refresh token has been revoked |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Logout

Revoke a refresh token to end the session.

**Endpoint:** `POST /auth/logout`

**Request Body:**
```json
{
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4..."
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Logout successful"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Missing refresh token |
| 500 | `INTERNAL_ERROR` | Server error |

---

## Email Verification

### Verify Email

Verify user's email address using the token sent via email.

**Endpoint:** `POST /auth/verify-email`

**Request Body:**
```json
{
  "token": "abc123def456..."
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Email verified successfully"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Missing token |
| 400 | `INVALID_TOKEN` | Token is invalid |
| 400 | `TOKEN_EXPIRED` | Token has expired |
| 400 | `ALREADY_VERIFIED` | Email already verified |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Resend Verification

Request a new verification email.

**Endpoint:** `POST /user/resend-verification`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Verification email sent"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `ALREADY_VERIFIED` | Email already verified |
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |

---

## Password Management

### Forgot Password

Request a password reset email.

**Endpoint:** `POST /auth/forgot-password`

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "If the email exists, a reset link has been sent"
}
```

**Note:** For security, this endpoint always returns success even if the email doesn't exist.

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid email format |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Reset Password

Reset password using the token from email.

**Endpoint:** `POST /auth/reset-password`

**Request Body:**
```json
{
  "token": "reset_token_from_email...",
  "new_password": "NewSecurePass456"
}
```

**Validation Rules:**
- `token`: Required
- `new_password`: Required, min 8 characters, must contain letters and numbers

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Password reset successful"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid input data |
| 400 | `INVALID_TOKEN` | Token is invalid |
| 400 | `TOKEN_EXPIRED` | Token has expired |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Change Password

Change password for authenticated user.

**Endpoint:** `POST /user/change-password`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "current_password": "OldPassword123",
  "new_password": "NewSecurePass456"
}
```

**Validation Rules:**
- `current_password`: Required
- `new_password`: Required, min 8 characters, must contain letters and numbers

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid input data |
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 401 | `INVALID_PASSWORD` | Current password is incorrect |
| 422 | `SAME_PASSWORD` | New password same as current |
| 500 | `INTERNAL_ERROR` | Server error |

---

## User

### Get Current User

Get the authenticated user's profile.

**Endpoint:** `GET /user/me`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "full_name": "John Doe",
    "email_verified": true,
    "roles": ["user"],
    "permissions": ["read:profile", "update:profile"],
    "created_at": "2025-01-20T10:30:00Z",
    "updated_at": "2025-01-21T15:45:00Z"
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 401 | `TOKEN_EXPIRED` | Access token has expired |
| 500 | `INTERNAL_ERROR` | Server error |

---

## Sessions

### List Sessions

Get all active sessions for the authenticated user.

**Endpoint:** `GET /sessions/`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "sessions": [
      {
        "id": "session-uuid-1",
        "device_info": "Chrome on macOS",
        "ip_address": "192.168.1.1",
        "created_at": "2025-01-20T10:30:00Z",
        "last_used_at": "2025-01-21T08:00:00Z",
        "is_current": true
      },
      {
        "id": "session-uuid-2",
        "device_info": "Safari on iPhone",
        "ip_address": "192.168.1.50",
        "created_at": "2025-01-19T14:20:00Z",
        "last_used_at": "2025-01-20T18:30:00Z",
        "is_current": false
      }
    ],
    "total": 2
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Revoke Session

Revoke a specific session by ID.

**Endpoint:** `DELETE /sessions/:id`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id`: Session ID (UUID)

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Session revoked"
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 404 | `SESSION_NOT_FOUND` | Session does not exist |
| 500 | `INTERNAL_ERROR` | Server error |

---

### Revoke All Sessions

Revoke all sessions except the current one.

**Endpoint:** `DELETE /sessions/`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `include_current`: boolean (optional, default: false) - If true, also revokes the current session

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "All sessions revoked",
  "data": {
    "revoked_count": 3
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 401 | `UNAUTHORIZED` | Missing or invalid access token |
| 500 | `INTERNAL_ERROR` | Server error |

---

## Error Codes

### Standard Error Response Format

```json
{
  "success": false,
  "message": "Human readable error message",
  "error": {
    "code": "ERROR_CODE",
    "details": {}
  }
}
```

### Validation Error Format

```json
{
  "success": false,
  "message": "Validation failed",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": {
      "fields": {
        "email": "Invalid email format",
        "password": "Password must be at least 8 characters"
      }
    }
  }
}
```

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `INVALID_TOKEN` | 400/401 | Token is invalid or malformed |
| `TOKEN_EXPIRED` | 401 | Token has expired |
| `UNAUTHORIZED` | 401 | Authentication required |
| `INVALID_CREDENTIALS` | 401 | Wrong email or password |
| `INVALID_PASSWORD` | 401 | Current password incorrect |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `ACCOUNT_LOCKED` | 403 | Account temporarily locked |
| `ACCOUNT_INACTIVE` | 403 | Account is deactivated |
| `NOT_FOUND` | 404 | Resource not found |
| `EMAIL_EXISTS` | 409 | Email already registered |
| `ALREADY_VERIFIED` | 409 | Email already verified |
| `SAME_PASSWORD` | 422 | New password same as old |
| `RATE_LIMITED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Server error |

---

## Rate Limiting

Rate limiting is applied to protect against abuse:

| Endpoint | Limit | Window |
|----------|-------|--------|
| POST /auth/login | 5 attempts | 15 minutes |
| POST /auth/register | 3 attempts | 1 hour |
| POST /auth/forgot-password | 3 attempts | 1 hour |
| POST /user/resend-verification | 3 attempts | 1 hour |
| All other endpoints | 100 requests | 1 minute |

Rate limit headers are included in responses:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1705750800
```

When rate limited:
```json
{
  "success": false,
  "message": "Too many requests, please try again later",
  "error": {
    "code": "RATE_LIMITED",
    "details": {
      "retry_after": 60
    }
  }
}
```

---

## Authentication Headers

For protected endpoints, include the access token in the Authorization header:

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### Token Expiration

- **Access Token**: 15 minutes
- **Refresh Token**: 30 days

When an access token expires, use the refresh token endpoint to get a new one.
