package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/services"
)

// AuthMiddleware provides authentication middleware
type AuthMiddleware struct {
	userService services.UserService
}

// NewAuthMiddleware creates a new auth middleware instance
func NewAuthMiddleware(userService services.UserService) *AuthMiddleware {
	return &AuthMiddleware{
		userService: userService,
	}
}

// SessionRequired middleware validates session ID and adds user context
func (m *AuthMiddleware) SessionRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := m.extractSessionID(c)
		if sessionID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Session ID required",
				"details": "Provide session ID in Authorization header or X-Session-ID header",
			})
			c.Abort()
			return
		}

		// Validate session and get user
		user, err := m.userService.ValidateSession(sessionID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired session",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Refresh session activity
		if err := m.userService.RefreshSession(sessionID); err != nil {
			// Log error but don't fail the request
			// In production, you might want to log this properly
		}

		// Add user context to request
		c.Set("session_id", sessionID)
		c.Set("user_id", user.ID.Hex())
		c.Set("username", user.Username)
		c.Set("user", user)

		c.Next()
	}
}

// OptionalSession middleware extracts session ID if present but doesn't require it
func (m *AuthMiddleware) OptionalSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := m.extractSessionID(c)
		if sessionID != "" {
			// Try to validate session
			user, err := m.userService.ValidateSession(sessionID)
			if err == nil {
				// Refresh session activity
				if err := m.userService.RefreshSession(sessionID); err != nil {
					// Log error but don't fail the request
				}

				// Add user context to request
				c.Set("session_id", sessionID)
				c.Set("user_id", user.ID.Hex())
				c.Set("username", user.Username)
				c.Set("user", user)
			}
		}

		c.Next()
	}
}

// extractSessionID extracts session ID from various sources
func (m *AuthMiddleware) extractSessionID(c *gin.Context) string {
	// Try Authorization header first (Bearer token format)
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			return parts[1]
		}
	}

	// Try X-Session-ID header
	sessionID := c.GetHeader("X-Session-ID")
	if sessionID != "" {
		return sessionID
	}

	// Try query parameter
	sessionID = c.Query("session_id")
	if sessionID != "" {
		return sessionID
	}

	return ""
}