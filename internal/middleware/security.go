package middleware

import (
	"github.com/gofiber/fiber/v2"
)

type SecurityConfig struct {
	XSSProtection         string
	ContentTypeNosniff    string
	XFrameOptions         string
	ReferrerPolicy        string
	PermissionsPolicy     string
	ContentSecurityPolicy string
}

func DefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
		PermissionsPolicy:     "geolocation=(), microphone=(), camera=()",
		ContentSecurityPolicy: "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; object-src 'none'; frame-ancestors 'none';",
	}
}

func SecurityHeaders(config ...SecurityConfig) fiber.Handler {
	cfg := DefaultSecurityConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *fiber.Ctx) error {
		c.Set("X-XSS-Protection", cfg.XSSProtection)
		c.Set("X-Content-Type-Options", cfg.ContentTypeNosniff)
		c.Set("X-Frame-Options", cfg.XFrameOptions)
		c.Set("Referrer-Policy", cfg.ReferrerPolicy)
		c.Set("Permissions-Policy", cfg.PermissionsPolicy)

		if cfg.ContentSecurityPolicy != "" {
			c.Set("Content-Security-Policy", cfg.ContentSecurityPolicy)
		}

		c.Set("X-Download-Options", "noopen")
		c.Set("X-DNS-Prefetch-Control", "off")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Set("X-Permitted-Cross-Domain-Policies", "none")

		c.Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
		c.Set("Pragma", "no-cache")
		c.Set("Expires", "0")

		return c.Next()
	}
}
