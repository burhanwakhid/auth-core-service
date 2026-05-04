package handler

import (
	"errors"

	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/internal/feature/auth/service"
	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type SessionHandler struct {
	sessionService service.SessionService
}

func NewSessionHandler(sessionService service.SessionService) *SessionHandler {
	return &SessionHandler{
		sessionService: sessionService,
	}
}

func (h *SessionHandler) GetActiveSessions(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	deviceID := c.Locals("deviceID").(string)

	result, err := h.sessionService.GetActiveSessions(c.Context(), userID, deviceID)
	if err != nil {
		return response.InternalError(c)
	}

	return response.Success(c, result)
}

func (h *SessionHandler) RevokeSession(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	deviceID := c.Locals("deviceID").(string)

	sessionID := c.Params("id")
	if sessionID == "" {
		var req request.RevokeSessionRequest
		if err := c.BodyParser(&req); err != nil {
			return response.BadRequest(c, "Invalid request body")
		}
		sessionID = req.SessionID
	}

	if sessionID == "" {
		return response.BadRequest(c, "Session ID is required")
	}

	err := h.sessionService.RevokeSession(c.Context(), userID, sessionID, deviceID)
	if err != nil {
		if errors.Is(err, service.ErrSessionNotFound) {
			return response.NotFound(c, "Session not found")
		}
		if errors.Is(err, service.ErrCannotRevokeCurrentSession) {
			return response.BadRequest(c, "Cannot revoke current session. Use logout instead.")
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Session revoked successfully", nil)
}

func (h *SessionHandler) RevokeAllSessions(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	deviceID := c.Locals("deviceID").(string)

	excludeCurrent := c.QueryBool("exclude_current", true)

	var revokedCount int64
	var err error

	if excludeCurrent {
		revokedCount, err = h.sessionService.RevokeAllSessions(c.Context(), userID, deviceID)
	} else {
		revokedCount, err = h.sessionService.RevokeAllSessionsIncludingCurrent(c.Context(), userID)
	}

	if err != nil {
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Sessions revoked successfully", map[string]int64{
		"revoked_count": revokedCount,
	})
}
