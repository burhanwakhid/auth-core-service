package middleware

import (
	"strings"

	"github.com/burhon94/auth-core-service/pkg/jwt"
	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type AuthMiddleware struct {
	jwtManager *jwt.JWTManager
}

func NewAuthMiddleware(jwtManager *jwt.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Unauthorized(c, "Authorization header is required")
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			return response.Unauthorized(c, "Invalid authorization header format")
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			return response.Unauthorized(c, "Token is required")
		}

		claims, err := m.jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			switch err {
			case jwt.ErrExpiredToken:
				return response.ErrorWithCode(c, fiber.StatusUnauthorized, "Token has expired", "TOKEN_EXPIRED")
			case jwt.ErrTokenNotValidYet:
				return response.Unauthorized(c, "Token not valid yet")
			default:
				return response.Unauthorized(c, "Invalid token")
			}
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)
		c.Locals("deviceID", claims.DeviceID)
		c.Locals("claims", claims)

		return c.Next()
	}
}

func (m *AuthMiddleware) OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Next()
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			return c.Next()
		}

		claims, err := m.jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			return c.Next()
		}

		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)
		c.Locals("deviceID", claims.DeviceID)
		c.Locals("claims", claims)

		return c.Next()
	}
}

func GetUserID(c *fiber.Ctx) string {
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return ""
	}
	return userID
}

func GetEmail(c *fiber.Ctx) string {
	email, ok := c.Locals("email").(string)
	if !ok {
		return ""
	}
	return email
}

func GetRoles(c *fiber.Ctx) []string {
	roles, ok := c.Locals("roles").([]string)
	if !ok {
		return nil
	}
	return roles
}

func GetPermissions(c *fiber.Ctx) []string {
	permissions, ok := c.Locals("permissions").([]string)
	if !ok {
		return nil
	}
	return permissions
}

func GetDeviceID(c *fiber.Ctx) string {
	deviceID, ok := c.Locals("deviceID").(string)
	if !ok {
		return ""
	}
	return deviceID
}

func GetClaims(c *fiber.Ctx) *jwt.Claims {
	claims, ok := c.Locals("claims").(*jwt.Claims)
	if !ok {
		return nil
	}
	return claims
}

func IsAuthenticated(c *fiber.Ctx) bool {
	return GetUserID(c) != ""
}
