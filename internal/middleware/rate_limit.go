package middleware

import (
	"sync"
	"time"

	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type RateLimitConfig struct {
	Max       int
	WindowSec int
	KeyFunc   func(*fiber.Ctx) string
	Message   string
	SkipFunc  func(*fiber.Ctx) bool
}

type rateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	config   RateLimitConfig
}

type visitor struct {
	count    int
	lastSeen time.Time
}

func NewRateLimiter(config RateLimitConfig) fiber.Handler {
	if config.Max == 0 {
		config.Max = 100
	}
	if config.WindowSec == 0 {
		config.WindowSec = 60
	}
	if config.KeyFunc == nil {
		config.KeyFunc = func(c *fiber.Ctx) string {
			return c.IP()
		}
	}
	if config.Message == "" {
		config.Message = "Too many requests. Please try again later."
	}

	rl := &rateLimiter{
		visitors: make(map[string]*visitor),
		config:   config,
	}

	go rl.cleanup()

	return rl.handler
}

func (rl *rateLimiter) handler(c *fiber.Ctx) error {
	if rl.config.SkipFunc != nil && rl.config.SkipFunc(c) {
		return c.Next()
	}

	key := rl.config.KeyFunc(c)
	window := time.Duration(rl.config.WindowSec) * time.Second

	rl.mu.Lock()
	v, exists := rl.visitors[key]
	now := time.Now()

	if !exists {
		rl.visitors[key] = &visitor{count: 1, lastSeen: now}
		rl.mu.Unlock()
		return c.Next()
	}

	if now.Sub(v.lastSeen) > window {
		v.count = 1
		v.lastSeen = now
		rl.mu.Unlock()
		return c.Next()
	}

	v.count++
	v.lastSeen = now

	if v.count > rl.config.Max {
		rl.mu.Unlock()
		retryAfter := int(window.Seconds()) - int(now.Sub(v.lastSeen).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		c.Set("Retry-After", string(rune(retryAfter)))
		c.Set("X-RateLimit-Limit", string(rune(rl.config.Max)))
		c.Set("X-RateLimit-Remaining", "0")
		return response.TooManyRequests(c, rl.config.Message)
	}

	remaining := rl.config.Max - v.count
	rl.mu.Unlock()

	c.Set("X-RateLimit-Limit", string(rune(rl.config.Max)))
	c.Set("X-RateLimit-Remaining", string(rune(remaining)))

	return c.Next()
}

func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		window := time.Duration(rl.config.WindowSec) * time.Second
		threshold := time.Now().Add(-window * 2)

		for key, v := range rl.visitors {
			if v.lastSeen.Before(threshold) {
				delete(rl.visitors, key)
			}
		}
		rl.mu.Unlock()
	}
}

func IPRateLimit(max int, windowSec int) fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       max,
		WindowSec: windowSec,
		KeyFunc: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})
}

func UserRateLimit(max int, windowSec int) fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       max,
		WindowSec: windowSec,
		KeyFunc: func(c *fiber.Ctx) string {
			userID := GetUserID(c)
			if userID != "" {
				return "user:" + userID
			}
			return "ip:" + c.IP()
		},
	})
}

func EndpointRateLimit(max int, windowSec int) fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       max,
		WindowSec: windowSec,
		KeyFunc: func(c *fiber.Ctx) string {
			return c.IP() + ":" + c.Path() + ":" + c.Method()
		},
	})
}

func LoginRateLimit() fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       5,
		WindowSec: 300,
		KeyFunc: func(c *fiber.Ctx) string {
			return "login:" + c.IP()
		},
		Message: "Too many login attempts. Please try again in 5 minutes.",
	})
}

func RegisterRateLimit() fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       3,
		WindowSec: 3600,
		KeyFunc: func(c *fiber.Ctx) string {
			return "register:" + c.IP()
		},
		Message: "Too many registration attempts. Please try again later.",
	})
}

func PasswordResetRateLimit() fiber.Handler {
	return NewRateLimiter(RateLimitConfig{
		Max:       3,
		WindowSec: 3600,
		KeyFunc: func(c *fiber.Ctx) string {
			return "reset:" + c.IP()
		},
		Message: "Too many password reset attempts. Please try again later.",
	})
}
