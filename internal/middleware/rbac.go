package middleware

import (
	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type RBACMiddleware struct{}

func NewRBACMiddleware() *RBACMiddleware {
	return &RBACMiddleware{}
}

func (m *RBACMiddleware) RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := GetRoles(c)
		if userRoles == nil {
			return response.Forbidden(c, "Access denied")
		}

		for _, requiredRole := range roles {
			if hasRole(userRoles, requiredRole) {
				return c.Next()
			}
		}

		return response.Forbidden(c, "Insufficient role privileges")
	}
}

func (m *RBACMiddleware) RequireAllRoles(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := GetRoles(c)
		if userRoles == nil {
			return response.Forbidden(c, "Access denied")
		}

		for _, requiredRole := range roles {
			if !hasRole(userRoles, requiredRole) {
				return response.Forbidden(c, "Insufficient role privileges")
			}
		}

		return c.Next()
	}
}

func (m *RBACMiddleware) RequirePermission(permissions ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userPermissions := GetPermissions(c)
		if userPermissions == nil {
			return response.Forbidden(c, "Access denied")
		}

		for _, requiredPermission := range permissions {
			if hasPermission(userPermissions, requiredPermission) {
				return c.Next()
			}
		}

		return response.Forbidden(c, "Insufficient permissions")
	}
}

func (m *RBACMiddleware) RequireAllPermissions(permissions ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userPermissions := GetPermissions(c)
		if userPermissions == nil {
			return response.Forbidden(c, "Access denied")
		}

		for _, requiredPermission := range permissions {
			if !hasPermission(userPermissions, requiredPermission) {
				return response.Forbidden(c, "Insufficient permissions")
			}
		}

		return c.Next()
	}
}

func (m *RBACMiddleware) RequireRoleOrPermission(role string, permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := GetRoles(c)
		userPermissions := GetPermissions(c)

		if hasRole(userRoles, role) {
			return c.Next()
		}

		if hasPermission(userPermissions, permission) {
			return c.Next()
		}

		return response.Forbidden(c, "Access denied")
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return NewRBACMiddleware().RequireRole(roles...)
}

func RequireAllRoles(roles ...string) fiber.Handler {
	return NewRBACMiddleware().RequireAllRoles(roles...)
}

func RequirePermission(permissions ...string) fiber.Handler {
	return NewRBACMiddleware().RequirePermission(permissions...)
}

func RequireAllPermissions(permissions ...string) fiber.Handler {
	return NewRBACMiddleware().RequireAllPermissions(permissions...)
}

func hasRole(userRoles []string, targetRole string) bool {
	for _, role := range userRoles {
		if role == targetRole {
			return true
		}
	}
	return false
}

func hasPermission(userPermissions []string, targetPermission string) bool {
	for _, permission := range userPermissions {
		if permission == targetPermission {
			return true
		}
		if matchWildcard(permission, targetPermission) {
			return true
		}
	}
	return false
}

func matchWildcard(pattern, target string) bool {
	if pattern == "*" {
		return true
	}

	patternLen := len(pattern)
	if patternLen > 0 && pattern[patternLen-1] == '*' {
		prefix := pattern[:patternLen-1]
		return len(target) >= len(prefix) && target[:len(prefix)] == prefix
	}

	return false
}
