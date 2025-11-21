package middleware

import (
	"mini-facebook-feed/pkg/response"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const (
	// UserIDHeader is the header name for user identification
	UserIDHeader = "X-User-ID"
	// UserIDContextKey is the key used to store user ID in fiber context
	UserIDContextKey = "userID"
)

// RequireUserID validates that X-User-ID header is present
// In a real system, this would validate a JWT token or session
func RequireUserID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Get(UserIDHeader)
		
		// Validate header is present
		if userID == "" {
			return response.Unauthorized(c, "X-User-ID header is required")
		}
		
		// Validate header is not just whitespace
		if strings.TrimSpace(userID) == "" {
			return response.BadRequest(c, "X-User-ID header cannot be empty")
		}
		
		// Store userID in context for handlers to access
		c.Locals(UserIDContextKey, userID)
		
		return c.Next()
	}
}

// GetUserID retrieves the user ID from the fiber context
// Should only be called after RequireUserID middleware
func GetUserID(c *fiber.Ctx) string {
	userID, ok := c.Locals(UserIDContextKey).(string)
	if !ok {
		return ""
	}
	return userID
}