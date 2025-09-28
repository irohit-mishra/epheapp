package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/services"
)

// RoomMiddleware provides room-related middleware
type RoomMiddleware struct {
	roomService services.RoomServiceInterface
}

// NewRoomMiddleware creates a new room middleware instance
func NewRoomMiddleware(roomService services.RoomServiceInterface) *RoomMiddleware {
	return &RoomMiddleware{
		roomService: roomService,
	}
}

// ValidateRoomExists middleware validates that a room exists and is accessible
func (m *RoomMiddleware) ValidateRoomExists() gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("id")
		if roomID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Room ID required",
			})
			c.Abort()
			return
		}

		// Get room to validate it exists
		room, err := m.roomService.GetRoom(roomID)
		if err != nil {
			if validationErr, ok := err.(*models.ValidationError); ok {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Room not found",
					"details": validationErr.Message,
				})
				c.Abort()
				return
			}
			
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to validate room",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Add room to context for use in handlers
		c.Set("room", room)
		c.Set("room_id", roomID)

		c.Next()
	}
}

// ValidateRoomParticipant middleware validates that the user is a participant in the room
func (m *RoomMiddleware) ValidateRoomParticipant() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.GetString("session_id")
		if sessionID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Session ID required",
			})
			c.Abort()
			return
		}

		// Get room from context (should be set by ValidateRoomExists middleware)
		roomInterface, exists := c.Get("room")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Room not found in context",
			})
			c.Abort()
			return
		}

		room, ok := roomInterface.(*models.Room)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid room type in context",
			})
			c.Abort()
			return
		}

		// Check if user is a participant
		if !room.IsParticipant(sessionID) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied",
				"details": "You are not a participant in this room",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ValidateRoomActive middleware validates that the room is still active
func (m *RoomMiddleware) ValidateRoomActive() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get room from context (should be set by ValidateRoomExists middleware)
		roomInterface, exists := c.Get("room")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Room not found in context",
			})
			c.Abort()
			return
		}

		room, ok := roomInterface.(*models.Room)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid room type in context",
			})
			c.Abort()
			return
		}

		// Check if room is active
		if !room.IsActive {
			c.JSON(http.StatusGone, gin.H{
				"error": "Room is no longer active",
			})
			c.Abort()
			return
		}

		// Check if room has expired
		if room.IsExpired() {
			c.JSON(http.StatusGone, gin.H{
				"error": "Room has expired",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}